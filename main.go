package main



func main() {
	kvStore := NewStore(20)

	kvStore.SetKeyWithEncryption("a","hey can you see me")


}