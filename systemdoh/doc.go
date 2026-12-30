/*
Package systemdoh tries to give a ray of hope in the dark, cold, and unpleasant
systemd valley of tears. FOr once, it helps with connecting to systemd with
correct [context.Context] handling. For direct systemd connections via the
system bus (as opposed to the private API endpoint) [Conn] provides the client
IDs, such as when dealing with transient unit references, otherwise wrapping a
systemd [sddbus.Conn].

# Connecting to systemd

Talking with systemd can be done via two different ways of connecting:

  - [NewDirectConnection] connects directly to systemd via “/run/systemd/private”.
  - [NewSystemBusConnection] connects via the system dbus “/run/dbus/system_bus_socket”.

Please note that direct connections do not support ClientIDs (such as “:1.666”,
see [Conn.ClientIDs]), while system dbus supports them.

# Checking Errors

[IsUnitExists] and the more universal [IsDbusErrorWithName] help with checking
for specific systemd errors.
*/
package systemdoh
