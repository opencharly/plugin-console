package console

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// fakeCore answers `project` for the deployment app, of kind pod, and `console` as a terminal that echoes
// the input back in capitals and ends when the input ends. It keeps the sizes and the request it was sent.
type fakeCore struct {
	pb.UnimplementedCharlyServer
	mu    sync.Mutex
	asked []string
	sizes []spec.StreamResize
	fails bool
	holds bool // the console does not end with its input
}

func (c *fakeCore) Project(_ context.Context, in *pb.ProjectInput) (*pb.ProjectOutput, error) {
	var request struct {
		Identity string `json:"identity"`
	}
	if err := json.Unmarshal(in.GetProject(), &request); err != nil {
		return nil, err
	}
	if request.Identity != "app" {
		return nil, callerror.Answer(callerror.Errorf("not_found", "no node %s", request.Identity))
	}
	answer, err := json.Marshal(spec.Resolved{Kind: "pod", Digest: spec.Digest("sha256:" + strings.Repeat("a", 64))})
	return &pb.ProjectOutput{Project: answer}, err
}

func (c *fakeCore) Console(stream pb.Charly_ConsoleServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	var header spec.CallHeader
	if err := json.Unmarshal(first.GetHeaderJson(), &header); err != nil {
		return err
	}
	c.mu.Lock()
	c.asked = append(c.asked, string(header.Key)+" "+string(first.GetInputJson()))
	c.mu.Unlock()
	if c.fails {
		return callerror.Answer(callerror.Errorf("unavailable", "the engine gives no console"))
	}
	for {
		frame, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			if c.holds { // a console with a terminal runs on after the input, until the caller ends the call
				<-stream.Context().Done()
				return stream.Context().Err()
			}
			return nil
		}
		if err != nil {
			return err
		}
		var arm spec.StreamWire
		if err := json.Unmarshal(frame.GetStreamJson(), &arm); err != nil {
			return err
		}
		switch {
		case arm.Resize != nil:
			c.mu.Lock()
			c.sizes = append(c.sizes, *arm.Resize)
			c.mu.Unlock()
		case arm.Chunk != nil:
			data, err := base64.StdEncoding.DecodeString(string(arm.Chunk.Data))
			if err != nil {
				return err
			}
			out := `{"chunk":{"stream":"stdout","data":"` + base64.StdEncoding.EncodeToString([]byte(strings.ToUpper(string(data)))) + `"}}`
			if err := stream.Send(&pb.TerminalFrame{StreamJson: []byte(out)}); err != nil {
				return err
			}
		}
	}
}

func dialed(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	register(server)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// pluginWithHost serves the plugin with core's connection in the context of its call.
type pluginWithHost struct {
	pb.CharlyServer
	core *grpc.ClientConn
}

func (p pluginWithHost) Run(stream pb.Charly_RunServer) error {
	return p.CharlyServer.Run(runWithHost{stream, p.core})
}

type runWithHost struct {
	pb.Charly_RunServer
	core *grpc.ClientConn
}

func (s runWithHost) Context() context.Context {
	return sdk.ContextWithExecutor(s.Charly_RunServer.Context(), sdk.NewInProcExecutor(pb.NewCharlyClient(s.core), Module))
}

// ran drives the `run` row with config, the input and the sizes of a window, and returns what the command
// printed and its exit status.
func ran(t *testing.T, core *fakeCore, config, input string, sizes ...spec.StreamResize) (stdout, stderr string, status int) {
	t.Helper()
	conn := dialed(t, func(s *grpc.Server) { pb.RegisterCharlyServer(s, core) })
	plugin := pb.NewCharlyClient(dialed(t, func(s *grpc.Server) { pb.RegisterCharlyServer(s, pluginWithHost{NewServer(), conn}) }))

	var words spec.Opaque
	if err := json.Unmarshal([]byte(config), &words); err != nil {
		t.Fatal(err)
	}
	window := make(chan spec.StreamResize, len(sizes))
	for _, size := range sizes {
		window <- size
	}
	close(window)
	header := []byte(`{"call_id":"` + strings.Repeat("a", 32) + `","key":"subcommand:console","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`)
	ctx := sdk.ContextWithCallHeader(t.Context(), header)
	var out, errs strings.Builder
	err := sdk.NewInProcExecutor(plugin, "").RunCommand(ctx, "subcommand:console",
		spec.RunInput{Config: words, Directory: spec.Directory(t.TempDir()), Format: "text"},
		sdk.CommandIO{Stdin: strings.NewReader(input), Resize: window, Stdout: &out, Stderr: &errs})
	var exit *sdk.ExitCodeError
	switch {
	case errors.As(err, &exit):
		status = exit.Code
	case err != nil:
		t.Fatalf("run %s: %v", config, err)
	}
	return out.String(), errs.String(), status
}

func TestConsoleCarriesTheTerminalBothWays(t *testing.T) {
	core := &fakeCore{}
	out, errs, status := ran(t, core, `{"deployment":"app"}`, "ls\n", spec.StreamResize{Height: 24, Width: 80})
	if status != 0 || out != "LS\n" || errs != "Ctrl-] leaves the console of app\r\n" {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out, errs)
	}
	if len(core.asked) != 1 || core.asked[0] != `kind:pod {"identity":"app"}` {
		t.Fatalf("core was asked %v", core.asked)
	}
	if len(core.sizes) != 1 || core.sizes[0].Height != 24 || core.sizes[0].Width != 80 {
		t.Fatalf("core was sent the sizes %v", core.sizes)
	}
}

func TestAFailedConsoleIsReported(t *testing.T) {
	out, errs, status := ran(t, &fakeCore{fails: true}, `{"deployment":"app"}`, "")
	if status != 1 || out != "" || !strings.Contains(errs, "the engine gives no console") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, out, errs)
	}
}

func TestAnUnknownDeploymentHasNoConsole(t *testing.T) {
	core := &fakeCore{}
	_, errs, status := ran(t, core, `{"deployment":"nope"}`, "")
	if status != 1 || !strings.Contains(errs, "no node nope") || len(core.asked) != 0 {
		t.Fatalf("status %d, stderr %q, core was asked %v", status, errs, core.asked)
	}
}

// What is typed after the key is not the console's, and the key ends the call once what came before it is read.
func TestTheKeyLeavesTheConsole(t *testing.T) {
	left := 0
	r := &leavingReader{from: strings.NewReader("ls\n\x1dgone\n"), left: func() { left++ }}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "ls\n" || left != 1 {
		t.Fatalf("read %q (%v), left %d times", got, err, left)
	}
}

// A console with a terminal does not end with its input, so the key ends the call (D-VENUE-6), and that is no failure.
func TestTheKeyEndsACallThatTheConsoleWouldHold(t *testing.T) {
	core := &fakeCore{holds: true}
	_, errs, status := ran(t, core, `{"deployment":"app"}`, "ls\n\x1d")
	if status != 0 || errs != "Ctrl-] leaves the console of app\r\n" {
		t.Fatalf("status %d, stderr %q", status, errs)
	}
}

// The key makes a cancelled console call no failure, unless core cancelled the command's own call (D-PROTO-8).
func TestACancelledCommandStaysCancelled(t *testing.T) {
	left := &leavingReader{}
	left.done.Store(true)
	gone := errors.New("canceled")
	over, cancel := context.WithCancel(t.Context())
	if err := ended(over, left, gone); err != nil {
		t.Fatalf("the caller left, yet %v", err)
	}
	cancel()
	if err := ended(over, left, gone); !errors.Is(err, gone) {
		t.Fatalf("core cancelled the call, yet %v", err)
	}
}
