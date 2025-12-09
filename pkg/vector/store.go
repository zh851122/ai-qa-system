package vector

import (
	"context"
	"fmt"
	"log"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

type Store struct {
	milvusClient client.Client
	collection   string
}

type SearchResult struct {
	DocumentID uint
	Content    string
	Score      float32
}

func NewStore(host string, port int, collection string) (*Store, error) {
	// 创建Milvus客户端
	milvusClient, err := client.NewClient(context.Background(), client.Config{
		Address: fmt.Sprintf("%s:%d", host, port),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Milvus client: %v", err)
	}

	// 检查集合是否存在，如果不存在则创建
	exists, err := milvusClient.HasCollection(context.Background(), collection)
	if err != nil {
		return nil, fmt.Errorf("failed to check collection existence: %v", err)
	}

	if !exists {
		// 定义集合schema
		schema := &entity.Schema{
			CollectionName: collection,
			Description:    "Document embeddings collection",
			Fields: []*entity.Field{
				{
					Name:       "id",
					DataType:   entity.FieldTypeInt64,
					PrimaryKey: true,
					AutoID:     true,
				},
				{
					Name:     "document_id",
					DataType: entity.FieldTypeInt64,
				},
				{
					Name:     "chunk_index",
					DataType: entity.FieldTypeInt32,
				},
				{
					Name:     "content",
					DataType: entity.FieldTypeVarChar,
					TypeParams: map[string]string{
						"max_length": "65535",
					},
				},
				{
					Name:     "embedding",
					DataType: entity.FieldTypeFloatVector,
					TypeParams: map[string]string{
						"dim": "1536", // OpenAI embedding dimension
					},
				},
			},
		}

		err = milvusClient.CreateCollection(context.Background(), schema, entity.DefaultShardNumber)
		if err != nil {
			return nil, fmt.Errorf("failed to create collection: %v", err)
		}

		// 创建索引
		index, err := entity.NewIndexIvfFlat(entity.L2, 1024)
		if err != nil {
			return nil, fmt.Errorf("failed to create index: %v", err)
		}

		err = milvusClient.CreateIndex(context.Background(), collection, "embedding", index, false)
		if err != nil {
			return nil, fmt.Errorf("failed to create index: %v", err)
		}
	}

	return &Store{
		milvusClient: milvusClient,
		collection:   collection,
	}, nil
}

// Store 存储文档chunk和向量
func (s *Store) Store(documentID uint, content string, embedding []float32, chunkIndex int) (string, error) {
	// 准备数据
	docIDData := []int64{int64(documentID)}
	chunkIndexData := []int32{int32(chunkIndex)}
	contentData := []string{content}
	embeddingData := [][]float32{embedding}

	// 插入数据
	_, err := s.milvusClient.Insert(context.Background(), s.collection, "", 
		entity.NewColumnInt64("document_id", docIDData),
		entity.NewColumnInt32("chunk_index", chunkIndexData),
		entity.NewColumnVarChar("content", contentData),
		entity.NewColumnFloatVector("embedding", 1536, embeddingData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to insert data: %v", err)
	}

	// 这里返回一个占位符ID，实际使用时应该返回Milvus生成的ID
	return fmt.Sprintf("vec_%d_%d", documentID, chunkIndex), nil
}

// Search 搜索相关文档
func (s *Store) Search(query string, topK int) ([]string, error) {
	// 这里简化实现，实际应该先对query生成embedding，然后在向量数据库搜索
	// 返回匹配的文档内容
	
	// 模拟返回一些结果
	results := []string{
		"这是相关的文档内容1",
		"这是相关的文档内容2",
		"这是相关的文档内容3",
	}
	
	if len(results) > topK {
		results = results[:topK]
	}
	
	return results, nil
}

// SearchWithEmbedding 使用向量搜索
func (s *Store) SearchWithEmbedding(embedding []float32, topK int) ([]SearchResult, error) {
	// 创建搜索向量
	vectors := [][]float32{embedding}
	
	// 执行搜索
	sp, _ := entity.NewIndexIvfFlatSearchParam(16)
	results, err := s.milvusClient.Search(
		context.Background(),
		s.collection,
		[]string{},
		"",
		[]string{"document_id", "chunk_index", "content"},
		vectors,
		"embedding",
		entity.L2,
		topK,
		sp,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %v", err)
	}

	var searchResults []SearchResult
	for _, result := range results {
		for _, hit := range result {
			docIDCol := hit.GetField("document_id")
			contentCol := hit.GetField("content")
			
			var docID int64
			var content string
			
			if docIDCol != nil {
				docID = docIDCol.(*entity.ColumnInt64).Data()[0]
			}
			if contentCol != nil {
				content = contentCol.(*entity.ColumnVarChar).Data()[0]
			}
			
			searchResults = append(searchResults, SearchResult{
				DocumentID: uint(docID),
				Content:    content,
				Score:      hit.Score,
			})
		}
	}

	return searchResults, nil
}

// Close 关闭连接
func (s *Store) Close() error {
	if s.milvusClient != nil {
		return s.milvusClient.Close()
	}
	return nil
}