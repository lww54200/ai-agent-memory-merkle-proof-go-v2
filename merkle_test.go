package merkle

import "testing"
func TestProofVerification(t *testing.T){ entries:=[][]byte{[]byte("decision one"),[]byte("conversation two"),[]byte("state three")}; tree:=New(entries); if tree.Root()==""{t.Fatal("empty root")}; proof:=tree.Proof(1); if !Verify(entries[1],1,tree.Root(),proof){t.Fatal("proof failed")}; if Verify([]byte("tampered"),1,tree.Root(),proof){t.Fatal("tamper accepted")} }
func TestAppendOnlyRootChanges(t *testing.T){ a:=New([][]byte{[]byte("a")}); b:=New([][]byte{[]byte("a"),[]byte("b")}); if a.Root()==b.Root(){t.Fatal("root should change after append")} }
