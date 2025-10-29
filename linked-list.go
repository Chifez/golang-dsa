package main

import "fmt"

type node struct {
	data int
	next *node
}

type linkedList struct{
 head *node
 length int	
}

func (l *linkedList) prepend (n *node){
	second := l.head
	l.head = n
	l.head.next = second
	l.length++
}

func (l linkedList) printListData(){
	printData:= l.head

	for l.length != 0 {
	fmt.Printf("%d<--->", printData.data)
	printData =  printData.next
	l.length--	
	}
	fmt.Printf("\n")
}

func (l *linkedList) deleteNode(value int){
	previousNode:= l.head

	if l.length == 0 {
		return
	}

 	if l.head.data == value{
		l.head = l.head.next
		l.length--
 	}

	for previousNode.next.data != value{
		if previousNode.next = nil{
			return
		}
		previousNode = previousNode.next
	}
	previousNode.next = previousNode.next.next
	l.length--
}


func main(){
	mylist := linkedList{}
	node1:= &node{data:48}
	node2:= &node{data:18}
	node3:= &node{data:16}

	mylist.prepend(node1)
	mylist.prepend(node2)
	mylist.prepend(node3)
	mylist.printListData()
	mylist.deleteNode(18)
	mylist.printListData()
	// fmt.Println(mylist)
}