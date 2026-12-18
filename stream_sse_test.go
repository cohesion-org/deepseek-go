package deepseek

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

func TestChatStreamDataWithoutSpace(t *testing.T) {
	stream := chatCompletionStream{reader: bufio.NewReader(strings.NewReader(
		": keep-alive\n\ndata:{\"id\":\"chat-chunk\"}\n\ndata:[DONE]\n\ndata: {\"id\":\"unexpected\"}\n\n",
	))}
	chunk, err := stream.Recv()
	if err != nil || chunk.ID != "chat-chunk" {
		t.Fatalf("Recv() = %v, %v; want chat-chunk", chunk, err)
	}
	if chunk, err := stream.Recv(); chunk != nil || err != io.EOF {
		t.Fatalf("Recv() = %v, %v; want EOF", chunk, err)
	}
}

func TestFIMStreamDataWithoutSpace(t *testing.T) {
	stream := fimCompletionStream{reader: bufio.NewReader(strings.NewReader(
		": keep-alive\n\ndata:{\"id\":\"fim-chunk\"}\n\ndata:[DONE]\n\ndata: {\"id\":\"unexpected\"}\n\n",
	))}
	chunk, err := stream.FIMRecv()
	if err != nil || chunk.ID != "fim-chunk" {
		t.Fatalf("FIMRecv() = %v, %v; want fim-chunk", chunk, err)
	}
	if chunk, err := stream.FIMRecv(); chunk != nil || err != io.EOF {
		t.Fatalf("FIMRecv() = %v, %v; want EOF", chunk, err)
	}
}
