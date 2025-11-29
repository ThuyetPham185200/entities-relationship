<p align="center">
  <img src="demo/demo.gif" alt="Demo" width="100%" />
</p>

# Entities Relationship

A microservices-based system for discovering direct and indirect relationships between entities (artists, people, provinces, cities, etc.) in viet nam and visualizing their connections as a graph.
The system focuses on scalable graph traversal, fast search performance, and real-time updates across services.

## Overview

The Entities Relationship System allows users to find connections between any two entities, even when the relationship is indirect (e.g., two singers share the same hometown).
The system includes:

- A distributed microservice backend built with Golang
- Graph data stored in PostgreSQL + cached in Redis
- A Trie-based search engine and BFS for finding paths between two entities
- Inter-service communication using gRPC and Kafka
- A lightweight frontend built using React/Next.js
- Real-time notifications via WebSocket

## Key Features

- Entity & Relationship Management: CRUD operations with typed relationships and metadata.
- Graph Traversal Engine (BFS/DFS): Finds relationship paths or multi-path relationships between two entities.
- Search Engine (Trie): auto-suggestion based on entity names.
- Microservices Architecture: Gateway, Entity Service, ERD Service, Search Service (for entities suggesting), SP (Search Path) Service, Notification Service.
- Real-time Updates: Kafka broadcasts change events; WebSocket pushes results to the user instantly.
- Frontend Visualization: Dynamic graph rendering for relationship exploration.
- Performance: Handles 5,000–10,000 relationship queries with ~30% CPU on a personal machine.


# High-Level Design
<p align="center">
  <img src="demo/er_hld.png" alt="Demo" width="100%" />
</p>