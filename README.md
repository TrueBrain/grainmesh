# grainmesh

Clustered virtual actors for Go: you focus on your application, we handles the rest.

## Goals

The goal of this library is to make it as easy as possible to create your own self-hosted distributed system with virtual actors.

`grainmesh` has the following capabilities:
- **Self-hosted**: No need for cloud subscriptions and "pay-per-execution" plans.
- **Self-contained**: No external application runtime dependencies (like Redis, Kafka, PostgreSQL, etc.).
- **Self-healing**: Cluster eventually converges to a consistent state.
- **High performance**: Can process thousands of messages per second on a single CPU core.
- **Scales horizontally**: Add nodes to increase throughput.
- **Extensible**: Extensions add shared functionality for applications to use.

Before adopting `grainmesh`, be aware of these trade-offs:
- **No zero-downtime**: While the cluster is rebalancing because of node join/leave, requests cannot always be routed, resulting in failed requests.
  Retrying the request a fraction of a second later almost always succeeds, as these interruptions are often short-lived.
- **No relocation**: When a node shuts down, all application instances on that node are stopped.
  They are not automatically relocated to another node.
  On the next message for an instance, a new node will be assigned to the instance, and it will be activated there.
  If your cluster has nodes that come and go like every 5 minutes, this library is not for you.

## Requirements

- Golang 1.25+

## Usage

In short:

```go
func (a *DemoApp) OnStart(ctx app.Context) error {
	return nil
}

func (a *DemoApp) OnMessage(ctx app.Context, msg message.Message) (message.Message, error) {
	switch m := msg.(type) {
	case *messages.HelloMsg:
		// ...
		return nil, nil

	default:
		return nil, fmt.Errorf("unknown message type")
	}
}

func (a *DemoApp) OnStop(ctx app.Context) error {
	return nil
}
```

## Getting Started

There are three components to a small clusters:
1) your application(s).
2) an ingress (so the cluster can accept external traffic).
3) a scheduler (so you can schedule messages).

All three can be found as examples in the [./examples](examples) folder.
Let's start them all up and see how it works.
Run this in three different terminals:

```bash
SH_CONFIG_NAME=examples/scheduler/config.example.yaml go run ./examples/scheduler
IG_CONFIG_NAME=examples/ingress/config.example.yaml go run ./examples/ingress
DEMO_CONFIG_NAME=examples/demo/config.example.yaml go run ./examples/demo
```

You can now make a call to the ingress, and see how the traffic flows:

```bash
curl -v http://localhost:9082/
```

This will send a message to the `ingress` node, which forwards (via `grainmesh`) it to the `DemoApp` on the `demo` node.
The `DemoApp` replies to this with a response, which is returned to the user.
Additionally, the `DemoApp` will schedule a message, which the `scheduler` will deliver a few seconds later to the same `DemoApp` instance.

Now copy these examples to your own project, and start modifying!

## Core Concepts

### Application

A distributed system is often a collection of different smaller applications working together.
Each type of application is called an Application.

Each Application should do one job, and do that well.
By creating several Applications, a distributed system can be created to perform complex tasks.

A message for an Application is always targeted at a specific ID (called an Instance).
That ID is unique per Application across the cluster; at most one Instance with a given application+ID is active at any time.

Applications are stateless by default.
By using the `storage` extension, Applications can be made stateful.

### Cluster

The system is designed to be simple to set up and easy to use.
It has little to no configuration, and will out-of-the-box do the right thing in most scenarios (both during development and in production).

The only thing each node needs to know on startup: where one (or more) of the other nodes in the cluster are.
After it finds one node, it will auto-discover all the other nodes and join the cluster.

When adding extra nodes of the same Application type to your cluster, the cluster will automatically rebalance the Instances between those nodes.
If a node crashes, gets disconnected, or is shut down, the cluster will automatically rebalance itself over the remaining nodes.

This library uses [memberlist](https://github.com/hashicorp/memberlist) for discovery and [consistent](https://github.com/buraksezer/consistent) for data placement to achieve this.

### Roles

There are two types of roles a node can have:
- `passive`: these are nodes that participate in the cluster, but don't host any Applications themselves.
  These are often ingress nodes, that accept traffic and call the right node to handle the request for the given Application+ID.
- `active`: these are nodes that participate in the cluster, and host one or more Applications.

### Ask and Tell

There are two types of requests you can make:
- `Ask`: make a request, expecting an answer.
- `Tell`: make a request, without expecting an answer.

## Lifecycle

### Activation

Instances are activated on-demand upon receiving the first message.
Each unique instance ID gets its own Instance, and all further messages will be delivered to that same Instance.

### Passivation

After a configurable period (default: 2 minutes) of inactivity, the Instance is passivated.
It will be unloaded from memory.
Any new message sent to the same unique instance ID will restart the Instance automatically.

## Extensions

Extensions add shared functionality for Applications.
Each Instance automatically instantiates the extension, making it ready to use as soon as an Instance is started.

### Scheduler

This extension offers a persistent scheduler, that an Instance can use to a schedule message to itself.
A single Instance can only run a single schedule; starting a new schedule will remove the previous schedule.

Examples for how this scheduler can be used:
- Check for remote state changes on regular intervals.
- Expire webshop carts: if an Instance hasn't seen activity in the last 5 minutes, delete the cart.

Note: this extension requires one or more nodes running the Scheduler application.

### Storage

On startup, every Instance starts fresh.
This means that after passivation, the next message will start with a fresh instance.

To have persistence between runs, one can use the `storage` extension.

The storage extension is a lightweight wrapper around SQLite, that creates a (small) new database for each Instance.
The Instance can safely store and retrieve information from this storage extension, giving the Instance a state it can remember.

You can load your state in the `OnStart()`, and update the state during `OnMessage()`.
It is not advised to wait with storing your state in the `OnStop()`, as a process can (however unlikely) be terminated unexpectedly.

This extension uses the embedded SQLite engine, ensuring a very low latency to read/write from the database.
Additionally, it uses the default `database/sql` interface to allow Instances full access to the database.

The SQLite database must be reachable wherever the Instance activates.
To ensure this, it is advised to mount the same NFS on all nodes, and host the database files in there.
This way, no matter where the Instance is starting, the SQLite database is available.
The SQLite database is opened using settings with this configuration in mind.

## FAQ

### How many nodes should I run?

Try to run each Application type on an odd number of nodes.
Odd node counts help even partition distribution and fault tolerance.
The default configuration is written with the assumption there are odd nodes in the cluster for each Application type.

This library is designed to run on a single node, up to thousands of nodes.
There is no (known) upper limit; although 3 or 5 nodes are the most common amounts to use.

### Is this an actor framework?

This library is similar to an actor framework, but with limited capability.
Although it implements the basic concepts (actors, mailbox, etc.), it is missing many common features that actor frameworks normally have.
For example, you can't spawn an actor on a specific node, set the "behaviour" of an actor, or spawn child actors.
It mainly focuses on "virtual actors" ("grains"), and takes some shortcuts for performance / reduced complexity to get there.

If you are looking for a more feature-complete actor framework, there are very well implemented alternatives like [goakt](https://github.com/Tochemey/goakt).
