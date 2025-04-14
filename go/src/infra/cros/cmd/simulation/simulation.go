package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Task struct {
	ID            int
	Type          string
	ExecutionTime int
	CreatedAt     time.Time
	ExecutedAt    time.Time
	duration      time.Duration
	poolType      string
}

var (
	numTasks             = 1000
	taskChannel          = make(chan Task, numTasks) // incoming tasks
	resultChannel        = make(chan Task)
	sharedPool           = make(chan struct{}, 100)
	classicPool          = make(chan struct{}, 50)
	alPool               = make(chan struct{}, 50)
	statsSharedPool      []time.Duration
	statsClassicPool     []time.Duration
	statsALPool          []time.Duration
	wg                   sync.WaitGroup
	totalTaskTimeClassic = 0
	totalTaskTimeAL      = 0
)

func main() {

	// Task Generation Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		id := 1
		for i := 1; i <= numTasks; i++ {
			time.Sleep(time.Duration(20 * time.Millisecond))

			task := Task{
				ID:        id,
				Type:      randomChoice(),
				CreatedAt: time.Now(),
				duration:  randomDuration(2000*time.Millisecond, 3000*time.Millisecond),
			}
			// fmt.Printf("Generated task: %d, type: %s, duration:%d\n", task.ID, task.Type, task.duration)

			taskChannel <- task
			id++
		}
		close(taskChannel) // Close the channel when all tasks are generated
		fmt.Println("Task generation finished.")
	}()

	// Task Dispatching Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for task := range taskChannel {
			wg.Add(1)
			go sharedHandler(task)
			if task.Type == "classic" {
				wg.Add(1)
				go classicHandler(task)
			} else {
				wg.Add(1)
				go alHandler(task)
			}
		}
		fmt.Println("Task dispatching finished.")
	}()

	// Result Processing Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		taskProcessed := 0
		for task := range resultChannel {
			if task.Type == "classic" {
				totalTaskTimeClassic = totalTaskTimeClassic + int(task.duration.Seconds())
			} else {
				totalTaskTimeAL = totalTaskTimeAL + int(task.duration.Seconds())
			}
			pendingTime := task.ExecutedAt.Sub(task.CreatedAt)
			if task.poolType == "shared" {
				statsSharedPool = append(statsSharedPool, pendingTime)
			} else if task.poolType == "classic" {
				statsClassicPool = append(statsClassicPool, pendingTime)
			} else {
				statsALPool = append(statsALPool, pendingTime)
			}
			taskProcessed++
			if taskProcessed == numTasks*2 { // Expecting two results per task (shared + specific)
				close(resultChannel)
				break
			}
		}
		fmt.Println("Result processing finished.")
	}()

	wg.Wait()

	fmt.Printf("Shared: # tasks: %d, Avg pending time: %.6f seconds\n", len(statsSharedPool), averageDuration(statsSharedPool).Seconds())
	fmt.Printf("Classic Only: # tasks: %d tasks, total task time: %d seconds, Avg pending time: %.6f seconds\n", len(statsClassicPool), totalTaskTimeClassic, averageDuration(statsClassicPool).Seconds())
	fmt.Printf("AL Only: # tasks: %d tasks, total task time: %d seconds, Avg pending time: %.6f seconds\n", len(statsALPool), totalTaskTimeAL, averageDuration(statsALPool).Seconds())
}

func sharedHandler(task Task) {
	defer wg.Done()
	sharedPool <- struct{}{}
	defer func() { <-sharedPool }()
	worker(task, "shared")
}

func classicHandler(task Task) {
	defer wg.Done()
	classicPool <- struct{}{}
	defer func() { <-classicPool }()
	worker(task, "classic")
}

func alHandler(task Task) {
	defer wg.Done()
	alPool <- struct{}{}
	defer func() { <-alPool }()
	worker(task, "al")
}

func worker(task Task, poolType string) {
	task.ExecutedAt = time.Now()
	// fmt.Printf("%s, %d, %.6f, %s\n", time.Now().Format(time.RFC3339Nano), task.ID, task.ExecutedAt.Sub(task.CreatedAt).Seconds(), poolType)
	task.poolType = poolType
	time.Sleep(task.duration)
	resultChannel <- task
}

func randomChoice() string {
	if rand.Float64() < 0.90 {
		return "classic"
	} else {
		return "al"
	}
}

func randomDuration(min, max time.Duration) time.Duration {
	delta := max - min
	return min + time.Duration(rand.Int63n(int64(delta)))
}

func averageDuration(stats []time.Duration) time.Duration {
	if len(stats) == 0 {
		return 0
	}

	var total time.Duration
	for _, d := range stats {
		total += d
	}

	return total / time.Duration(len(stats))
}
