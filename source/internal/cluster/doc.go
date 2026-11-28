// Package cluster is the cluster of ntpdir nodes: the signed and pinned channel between them, joining and leaving, the
// primary election, shared settings, rolling updates, the server history across the nodes, and what each node reports to the
// others.  It reaches its own node through ClusterHost.
package cluster
