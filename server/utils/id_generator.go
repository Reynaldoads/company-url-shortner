package utils

import "github.com/bwmarrin/snowflake"

type IDGenerator interface {
	GenerateID() int64
}

type SnowflakeGenerator struct {
	node *snowflake.Node
}

func NewSnowflakeGenerator(node *snowflake.Node) IDGenerator {
	return &SnowflakeGenerator{
		node: node,
	}
}

func (gen SnowflakeGenerator) GenerateID() int64 {
	return gen.node.Generate().Int64()
}
