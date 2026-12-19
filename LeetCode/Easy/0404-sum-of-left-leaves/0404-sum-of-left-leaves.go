/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func sumOfLeftLeaves(root *TreeNode) int {
    var sum int
    var visit func (cur *TreeNode, dir string)

    visit = func (cur *TreeNode, dir string) {
        if cur == nil {
            return
        }

        visit(cur.Left, "left")
        if dir == "left" && cur.Left == nil && cur.Right == nil{
            fmt.Println(cur.Val)
            sum += cur.Val
        }
        visit(cur.Right, "right")
    }

    visit(root, "")
    return sum
}