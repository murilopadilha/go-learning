package main 
import "fmt"

// Component interface 
type Member interface {
	printMemberInfo()
 }
 
 
 // Leaf
 type TeamMember struct {
	 name string
	 teamNumber int 
	 position string
 }
 
 func (t *TeamMember) printMemberInfo() {
	 fmt.Printf("Name: %s Team Number: %d Position: %s\n", t.name, t.teamNumber, t.position)
 }
 
 
// Composite 
 type Roster struct {
	 members []Member
	 name    string
 }
 
 // We'll implement the printMemberInfo method
 func (r *Roster) printMemberInfo() {
	 fmt.Println("Here's the roster for team: " + r.name)
	 for _, member := range r.members {
		 member.printMemberInfo()
	 }
 }
 
 func (r *Roster) add(m Member) {
	 r.members = append(r.members, m)
 }

 func main () {
 }
 