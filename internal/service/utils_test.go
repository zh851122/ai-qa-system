package service

import "testing"

func TestBuildContext(t *testing.T) {
	docs := []string{
		"这是第一个相关文档的内容",
		"这是第二个相关文档的内容",
	}

	context := buildContext(docs)
	expected := "参考文档：\n1. 这是第一个相关文档的内容\n2. 这是第二个相关文档的内容\n"

	if context != expected {
		t.Errorf("Expected: %s, got: %s", expected, context)
	}
}

func TestBuildContextEmpty(t *testing.T) {
	context := buildContext([]string{})
	if context != "" {
		t.Errorf("Expected empty context, got: %s", context)
	}
}

func TestSplitDocument(t *testing.T) {
	content := "这是一个测试文档内容，需要被分割成多个chunk。"
	chunkSize := 10

	chunks := splitDocument(content, chunkSize)

	if len(chunks) == 0 {
		t.Error("Expected at least one chunk, got none")
	}

	// 检查第一个chunk
	firstChunk := chunks[0]
	if len(firstChunk) > chunkSize {
		t.Errorf("Chunk size exceeds limit: %d > %d", len(firstChunk), chunkSize)
	}
}

func TestSplitDocumentShort(t *testing.T) {
	content := "短内容"
	chunkSize := 10

	chunks := splitDocument(content, chunkSize)

	if len(chunks) != 1 {
		t.Errorf("Expected 1 chunk, got %d", len(chunks))
	}

	if chunks[0] != content {
		t.Errorf("Expected '%s', got '%s'", content, chunks[0])
	}
}

func TestGenerateSessionID(t *testing.T) {
	sessionID1 := generateSessionID()
	sessionID2 := generateSessionID()

	if sessionID1 == sessionID2 {
		t.Error("Session IDs should be unique")
	}

	if len(sessionID1) == 0 {
		t.Error("Session ID should not be empty")
	}

	// 检查格式
	if sessionID1[:7] != "session_" {
		t.Errorf("Session ID should start with 'session_', got: %s", sessionID1)
	}
}

func TestHelperFunctions(t *testing.T) {
	// 测试空文档分割
	emptyChunks := splitDocument("", 10)
	if len(emptyChunks) != 0 {
		t.Errorf("Empty content should produce no chunks, got %d", len(emptyChunks))
	}

	// 测试单字符文档
	singleChunks := splitDocument("a", 1)
	if len(singleChunks) != 1 || singleChunks[0] != "a" {
		t.Errorf("Single character content should produce one chunk, got %v", singleChunks)
	}
}