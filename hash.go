package main

// implementation of a seperate chaining hashtable with GO
/* Seperate chaining hash table is a hash table is a hash table that resolves collisions
by storing data as linked lists in the array index of the hash table
*/
const ArraySize int = 7

// HashTable
type HashTable struct{
	array [ArraySize]*bucket
}

// The linked list
type bucket struct {
	head *bucketNode
}
// The bucketNode is a node or slot of the linked list with a pointer to the next node
type bucketNode struct{
	key string
	next *bucketNode
}

// SEARCH METHOD for hashtable
func (h *HashTable) Search(key string) {
	index :=hash(key)
	h.array[index].search(key)
}

// INSERT METHOD for hashtable
func (h *HashTable) Insert(key string) {
	index :=hash(key)
	h.array[index].insert(key)
}

// DELETE METHOD for hashtable
func(h *HashTable) Delete(key string) {
	index :=hash(key)
	h.array[index].delete(key)
}

// hash function that returns the hash value when a key is passed
func hash(key string) int {
	sum:=0
	for _,i:= range key{
		sum += (int(i))
	}

	return sum % ArraySize
}

// insert method ( i.e creating a linked list node) on the bucket(entire linked list)
func (b *bucket) insert(k string){
	if !b.search(k){
		newNode:= &bucketNode{key:k} // create a new node with the key
		newNode.next = b.head // set the next of the created new node to bucket head which could be currently empty or not
		b.head = newNode // now we set the head of the bucket to the new node created
	}
}


// search method (i.e search the linked list for this node with the key) returns true or false
func (b *bucket) search(k string) bool {
	currentNode := b.head
	for currentNode != nil{
		if currentNode.key == k{
			return true
		}
		currentNode = currentNode.next
	}
	return false
}

// delete method (i.e delete the linked list node with this key)
func (b *bucket) delete(k string){
	previousNode := b.head

	if b.head.key == k{
		b.head = b.head.next
	}

	for previousNode.next != nil{
		if previousNode.next.key == k{
			previousNode.next = previousNode.next.next
		}
		previousNode = previousNode.next
	}
}


func Init() *HashTable {
	result := &HashTable{}
	for i := range result.array{
		result.array[i] = &bucket{}
	}
	return result
}

func main() {
	hashTable := Init()
	
	hashTable.Insert("ERIC")
	hashTable.Insert("RANDY")
	hashTable.Insert("MERCY")

	hashTable.Delete("ERIC")
	hashTable.Search("ERIC")	
}