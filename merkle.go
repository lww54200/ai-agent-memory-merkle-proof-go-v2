package merkle

import (
  "crypto/sha256"
  "encoding/hex"
)

type ProofStep struct { Hash string `json:"hash"`; Side string `json:"side"` }
type Tree struct { Leaves [][]byte; Levels [][][]byte }
func hashLeaf(b []byte) []byte { h:=sha256.Sum256(append([]byte("leaf:"), b...)); return h[:] }
func hashNode(a,b []byte) []byte { x:=append(append([]byte("node:"), a...), b...); h:=sha256.Sum256(x); return h[:] }
func New(entries [][]byte) *Tree { t:=&Tree{Leaves:entries}; if len(entries)==0{return t}; cur:=make([][]byte,len(entries)); for i,e:=range entries{cur[i]=hashLeaf(e)}; t.Levels=append(t.Levels,cur); for len(cur)>1 { var next [][]byte; for i:=0;i<len(cur);i+=2{ right:=cur[i]; if i+1<len(cur){right=cur[i+1]}; next=append(next, hashNode(cur[i], right)) }; cur=next; t.Levels=append(t.Levels,cur) }; return t }
func (t *Tree) Root() string { if len(t.Levels)==0{return ""}; top:=t.Levels[len(t.Levels)-1]; return hex.EncodeToString(top[0]) }
func (t *Tree) Proof(index int) []ProofStep { if index<0 || len(t.Levels)==0 || index>=len(t.Levels[0]){return nil}; idx:=index; proof:=[]ProofStep{}; for level:=0; level<len(t.Levels)-1; level++ { nodes:=t.Levels[level]; sib:=idx^1; side:="right"; if sib<idx{side="left"}; if sib>=len(nodes){sib=idx}; proof=append(proof, ProofStep{Hash:hex.EncodeToString(nodes[sib]), Side:side}); idx/=2 }; return proof }
func Verify(leaf []byte, index int, root string, proof []ProofStep) bool { cur:=hashLeaf(leaf); for _,p:=range proof { h,err:=hex.DecodeString(p.Hash); if err!=nil{return false}; if p.Side=="left"{cur=hashNode(h,cur)}else{cur=hashNode(cur,h)} }; return hex.EncodeToString(cur)==root }
