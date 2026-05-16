package importer

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Neo4jClient struct {
	Driver neo4j.DriverWithContext
	Ctx    context.Context
}

func NewNeo4jClient(uri, username, password string) (*Neo4jClient, error) {
	ctx := context.Background()
	driver, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(username, password, ""))
	if err != nil {
		return nil, err
	}

	err = driver.VerifyConnectivity(ctx)
	if err != nil {
		return nil, err
	}

	return &Neo4jClient{
		Driver: driver,
		Ctx:    ctx,
	}, nil
}

func (c *Neo4jClient) Close() {
	c.Driver.Close(c.Ctx)
}

func (c *Neo4jClient) ImportData(label string, data []map[string]interface{}) error {
	session := c.Driver.NewSession(c.Ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(c.Ctx)

	_, err := session.ExecuteWrite(c.Ctx, func(tx neo4j.ManagedTransaction) (interface{}, error) {
		cypher := fmt.Sprintf("UNWIND $batch AS row CREATE (n:%s) SET n = row", label)
		_, err := tx.Run(c.Ctx, cypher, map[string]interface{}{"batch": data})
		return nil, err
	})

	return err
}
