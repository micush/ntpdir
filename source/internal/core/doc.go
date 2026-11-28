// Package core is the base of ntpdir that every other part builds on: the configuration and its checks, the gateway engines
// (VRRP, CARP, anycast, BGP, OSPF), the NTP service (chrony, its servers and pools, the self-check, the query statistics and
// the server history), the supervisor, certificates, backups, updates, captures, and the small helpers they share.
package core
