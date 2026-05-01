package main
import (
  "encoding/json"
  "fmt"
  merkle "github.com/lww54200/ai-agent-memory-merkle-proof-go-v2"
)
func main(){ entries:=[][]byte{[]byte("conversation: hello"),[]byte("decision: refuse unsafe transfer"),[]byte("state: task complete")}; t:=merkle.New(entries); proof:=t.Proof(1); out:=map[string]any{"root":t.Root(),"proof":proof,"verified":merkle.Verify(entries[1],1,t.Root(),proof)}; b,_:=json.MarshalIndent(out,"","  "); fmt.Println(string(b)) }
