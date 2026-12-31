/*
Package cgroupunits provides facilities for working with systemd slice, scope,
and service units that have Linux control groups (cgroups) associated with them.

# Note

This package is Linux-specific.

# Systemd resource-controlling units and cgroups

systemd uses Linux cgroups to organize processes and enforce resource control.
Service and scope units are associated with cgroups, while slice units establish
the hierarchical organization of these cgroups. The names of service, scope, and
slice units encode their position in this hierarchy, using a common naming
scheme that reflects the parent-child relationships between cgroups.

For example, a typical system might have the following hierarchy:

	-.slice
	├── system.slice
	│   ├── sshd.service
	│   ├── cron.service
	│   └── docker.service
	├── user.slice
	│   └── user-1000.slice
	│       ├── session-1.scope
	│       └── user@1000.service
	└── machine.slice

The corresponding cgroup hierarchy is exposed through the cgroup filesystem,
typically mounted at /sys/fs/cgroup on systems using the unified cgroup v2
hierarchy.

Systemd unit names and cgroup paths are different representations. Slice names
encode their hierarchical position, whereas service and scope units are
associated with cgroups below their respective slices. Thus, slice names encode
hierarchy, while cgroup hierarchy is not encoded in cgroup names but directly
represented by the filesystem hierarchy.

# Working with unit cgroups

The package provides functionality for relating systemd units to their
associated cgroups. This is useful when applications need to inspect resource
usage, understand process placement, or reason about resource limits in terms of
systemd units.

# Slice hierarchies

Slices provide the hierarchical structure used by systemd to organize services
and scopes. A service assigned to a nested slice inherits the resource
constraints imposed by its ancestors.

For example, a service assigned to "workload-batch.slice" belongs to the
following hierarchy:

	-.slice
	└── workload.slice
	    └── workload-batch.slice
	        └── example.service

Consequently, inspecting only the service's own cgroup may not provide the
complete picture of its effective resource constraints. Relevant constraints can
also be imposed by parent cgroups.

# Cgroup versions

Modern systemd installations generally use the unified cgroup v2 hierarchy. The
filesystem layout and available resource-control interfaces depend on the active
cgroup version.

# Ownership and delegation

systemd manages the cgroups associated with its units. Applications should not
arbitrarily create, remove, or modify cgroups owned by systemd. Where
applications need to manage their own cgroup hierarchy, they should use
systemd's delegation mechanism.

# Examples

The following examples connect to the system bus to retrieve the hierarchy of
systemd units. The examples sort the results for readability, as the order of
units returned by systemd is unspecified.

GetHierarchy returns slice units together with their service and scope units.
For example:

	ctx := context.Background()
	conn, err := dbus.NewSystemConnectionContext(ctx)
	if err != nil {
	    log.Fatal(err)
	}
	defer conn.Close()

	hierarchy := GetHierarchy(ctx, conn)

	keys := make([]string, 0, len(hierarchy))
	for slice := range hierarchy {
	    keys = append(keys, slice)
	}
	sort.Strings(keys)

	for _, slice := range keys {
	    children := hierarchy[slice]
	    sort.Strings(children)
	    fmt.Printf("%s: %s\n", slice, strings.Join(children, ", "))
	}

A possible result (depending on the running system) is:

	-.slice: init.scope, machine.slice, system.slice, user.slice
	system.slice: cron.service, dbus.service, sshd.service
	user.slice: user-1000.slice
	user-1000.slice: session-1.scope, user@1000.service

GetSlicesHierarchy returns only the slice hierarchy, omitting service and scope
units. This is useful when only the organizational structure of systemd slices
matters:

	hierarchy := GetSlicesHierarchy(ctx, conn)

	keys := make([]string, 0, len(hierarchy))
	for slice := range hierarchy {
	    keys = append(keys, slice)
	}
	sort.Strings(keys)

	for _, slice := range keys {
	    children := hierarchy[slice]
	    sort.Strings(children)
	    fmt.Printf("%s: %s\n", slice, strings.Join(children, ", "))
	}

A possible result is:

	-.slice: machine.slice, system.slice, user.slice
	user.slice: user-1000.slice

Both functions return a snapshot of the hierarchy at the time of the query.
Units whose relevant Slice property cannot be retrieved are omitted.
*/
package cgroupunits
