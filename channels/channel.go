package main

import (
	"fmt"
	"sync"
)

func processNum(numChan chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Processing Number", <-numChan)

	// to process multiple data
	// for num:= range numChan {
	// fmt.Println("Processing Number", num)} // no arrow required

}
func sum(numRes chan int, num1 int, num2 int) {
	result := num1 + num2
	numRes <- result
}
func main() {
	var wg sync.WaitGroup

	numChan := make(chan int)

	wg.Add(1)
	go processNum(numChan, &wg)

	numChan <- 5

	wg.Wait()
	fmt.Println("Finished")

	result := make(chan int)

	go sum(result, 4, 5)

	res := <-result
	fmt.Println(res)
	// gouroutines k apns mai baat karne ka tareeka
	// messageChan := make(chan string)

	// messageChan <- "ping" //data hum variable k andar send kr rhe hai
	// msg := <-messageChan  // recive kr rhe hai yaha
	// fmt.Println(msg)
	// used as a queue
}

// channels are blocking, jab tak second side ready nhi hai recive karne k liye
// all this was for sending

/*
 * CONCURRENCY NOTE: CHANNELS
 * 1. SYNCHRONIZATION: Unbuffered channels act as a rendezvous point.
 * 2. DIRECTIONALITY: You can restrict channels in function signatures:
 * - chan<- int (Send-only)
 * - <-chan int (Receive-only)
 * 3. THE "CLOSE" RULE:
 * - Close a channel only if you are the sender.
 * - Never close a channel from the receiver side.
 * - Reading from a closed channel returns the zero-value immediately.
 * 4. DEADLOCKS: If you send into a channel with no one to receive,
 * your program will deadlock. Always ensure there is a consumer.
 */

// channels can also behave like wait groups as they are blocking untill a data is recived.
// use waitgroup or channels
// multiple goroutines => wg
// single goroutine => channels
// go routine syncronizer

// func task(done chan bool) {
// 	derfer func () {done <- true} ()
// 	fmt.Println("Processing...")
// }

// func main() {
// 	done:= make(chan bool)
// 	go task(done)
// 	<-done
// }
// while using buffered channel closing it is required or it will be a dead lock
// use close()
// recive only channel emailChan <- chan string
// send only done chan<- bool

// select {
// case msg1 := <-ch1:
//     fmt.Println("Received", msg1)
// case msg2 := <-ch2:
//     fmt.Println("Received", msg2)
// case <-time.After(time.Second):
//     fmt.Println("Timed out!")
// }
