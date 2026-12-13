package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"os"

	"github.com/harsh-m-patil/ats-optimus-prime-lsp/analysis"
	"github.com/harsh-m-patil/ats-optimus-prime-lsp/lsp"
	"github.com/harsh-m-patil/ats-optimus-prime-lsp/rpc"
)

func main() {
	logger := getLogger()
	logger.Println("LSP started")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	state := analysis.NewState()
	writer := os.Stdout

	for scanner.Scan() {
		msg := scanner.Bytes()
		method, content, err := rpc.DecodeMessage(msg)
		if err != nil {
			logger.Println("decode error:", err)
			continue
		}

		if method == "" {
			continue
		}
		handleMessage(logger, writer, state, method, content)
	}
}

func handleMessage(logger *log.Logger, writer io.Writer, state analysis.State, method string, contents []byte) {
	logger.Println("method:", method)

	switch method {
	case "initialize":
		var request lsp.InitializeRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("initialize unmarshal:", err)
			return
		}
		if request.Params.ClientInfo != nil {
			logger.Printf("client: %s %s", request.Params.ClientInfo.Name, request.Params.ClientInfo.Version)
		}
		writeResponse(writer, lsp.NewInitializeResponse(request.ID))
	case "initialized":
		logger.Println("client initialized")
	case "shutdown":
		var request lsp.ShutdownRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("shutdown unmarshal:", err)
			return
		}
		writeResponse(writer, lsp.NewShutdownResponse(request.ID))
	case "exit":
		logger.Println("exit")
		os.Exit(0)
	case "textDocument/didOpen":
		var request lsp.DidOpenTextDocumentNotification
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("didOpen unmarshal:", err)
			return
		}
		publishDiagnostics(writer, request.Params.TextDocument.URI, state.OpenDocument(request.Params.TextDocument.URI, request.Params.TextDocument.Text))
	case "textDocument/didChange":
		var request lsp.DidChangeTextDocumentNotification
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("didChange unmarshal:", err)
			return
		}
		for _, change := range request.Params.ContentChanges {
			publishDiagnostics(writer, request.Params.TextDocument.URI, state.UpdateDocument(request.Params.TextDocument.URI, change.Text))
		}
	case "textDocument/didClose":
		var request lsp.DidCloseTextDocumentNotification
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("didClose unmarshal:", err)
			return
		}
		state.CloseDocument(request.Params.TextDocument.URI)
	case "textDocument/hover":
		var request lsp.HoverRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("hover unmarshal:", err)
			return
		}
		writeResponse(writer, state.Hover(request.ID, request.Params.TextDocument.URI, request.Params.Position))
	case "textDocument/definition":
		var request lsp.DefinitionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("definition unmarshal:", err)
			return
		}
		writeResponse(writer, state.Definition(request.ID, request.Params.TextDocument.URI, request.Params.Position))
	case "textDocument/codeAction":
		var request lsp.CodeActionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("codeAction unmarshal:", err)
			return
		}
		writeResponse(writer, state.TextDocumentCodeAction(request.ID, request.Params.TextDocument.URI, request.Params.Context))
	case "textDocument/completion":
		var request lsp.CompletionRequest
		if err := json.Unmarshal(contents, &request); err != nil {
			logger.Println("completion unmarshal:", err)
			return
		}
		writeResponse(writer, state.TextDocumentCompletion(request.ID, request.Params.TextDocument.URI, request.Params.Position))
	default:
		logger.Println("unhandled method:", method)
	}
}

func publishDiagnostics(writer io.Writer, uri string, diagnostics []lsp.Diagnostic) {
	writeResponse(writer, lsp.PublishDiagnosticsNotification{
		Notification: lsp.Notification{RPC: "2.0", Method: "textDocument/publishDiagnostics"},
		Params: lsp.PublishDiagnosticsParams{URI: uri, Diagnostics: diagnostics},
	})
}

func writeResponse(writer io.Writer, msg any) {
	_, _ = writer.Write([]byte(rpc.EncodeMessage(msg)))
}

func getLogger() *log.Logger {
	if path := os.Getenv("ATS_OPTIMUS_LOG"); path != "" {
		if path == "stderr" {
			return log.New(os.Stderr, "[ats-optimus-prime] ", log.Ldate|log.Ltime|log.Lshortfile)
		}
		logfile, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
		if err != nil {
			return log.New(os.Stderr, "[ats-optimus-prime] ", log.Ldate|log.Ltime|log.Lshortfile)
		}
		return log.New(logfile, "[ats-optimus-prime] ", log.Ldate|log.Ltime|log.Lshortfile)
	}
	return log.New(io.Discard, "[ats-optimus-prime] ", 0)
}