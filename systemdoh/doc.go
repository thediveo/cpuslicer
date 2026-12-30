/*
Package systemdoh tries to give a ray of hope in the dark, cold, and unpleasant
systemd valley of tears. FOr once, it helps with connecting to systemd with
correct [context.Context] handling. For direct systemd connections via the
system bus (as opposed to the private API endpoint) [Conn] provides the client
IDs, such as when dealing with transient unit references.
*/
package systemdoh
