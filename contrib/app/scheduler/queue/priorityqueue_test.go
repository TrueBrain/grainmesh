package queue_test

import (
	"container/heap"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/contrib/app/scheduler/queue"
)

func TestPriorityQueue_ordersByTriggerAt(t *testing.T) {
	t.Parallel()

	now := time.Now()
	pq := make(queue.PriorityQueue, 0)
	heap.Init(&pq)

	heap.Push(&pq, &queue.Item{InstanceID: "third", TriggerAt: now.Add(3 * time.Hour)})
	heap.Push(&pq, &queue.Item{InstanceID: "first", TriggerAt: now.Add(1 * time.Hour)})
	heap.Push(&pq, &queue.Item{InstanceID: "second", TriggerAt: now.Add(2 * time.Hour)})

	require.Equal(t, 3, pq.Len())

	var order []string
	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*queue.Item)
		order = append(order, item.InstanceID)
	}

	assert.Equal(t, []string{"first", "second", "third"}, order)
}

func TestPriorityQueue_removeArbitraryItem(t *testing.T) {
	t.Parallel()

	now := time.Now()
	pq := make(queue.PriorityQueue, 0)
	heap.Init(&pq)

	heap.Push(&pq, &queue.Item{InstanceID: "a", TriggerAt: now.Add(1 * time.Hour)})
	heap.Push(&pq, &queue.Item{InstanceID: "b", TriggerAt: now.Add(2 * time.Hour)})
	heap.Push(&pq, &queue.Item{InstanceID: "c", TriggerAt: now.Add(3 * time.Hour)})

	var index int
	for i, item := range pq {
		if item.InstanceID == "b" {
			index = i
		}
	}
	removed := heap.Remove(&pq, index).(*queue.Item)
	assert.Equal(t, "b", removed.InstanceID)

	require.Equal(t, 2, pq.Len())
	item := heap.Pop(&pq).(*queue.Item)
	assert.Equal(t, "a", item.InstanceID)
	item = heap.Pop(&pq).(*queue.Item)
	assert.Equal(t, "c", item.InstanceID)
}

func TestPriorityQueue_Swap_updatesHeapOrder(t *testing.T) {
	t.Parallel()

	now := time.Now()
	pq := make(queue.PriorityQueue, 0)
	heap.Init(&pq)

	// Push two items where the second push must sift up above the first,
	// exercising Swap()'s index bookkeeping.
	heap.Push(&pq, &queue.Item{InstanceID: "later", TriggerAt: now.Add(2 * time.Hour)})
	heap.Push(&pq, &queue.Item{InstanceID: "earlier", TriggerAt: now.Add(1 * time.Hour)})

	item := heap.Pop(&pq).(*queue.Item)
	assert.Equal(t, "earlier", item.InstanceID)
}
