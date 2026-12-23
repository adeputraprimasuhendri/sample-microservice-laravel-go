package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type treeQuery struct {
	RootID   *int64 `json:"root_id"`
	MaxDepth *int   `json:"max_depth"`
}

func (f *treeQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RootID, model.Exists[models.Category]()),
		rule.Field(&f.MaxDepth, rule.Min(1)),
	)
}

type treeNode struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	ParentID  *int64     `json:"parent_id"`
	SortOrder int64      `json:"sort_order"`
	Children  []treeNode `json:"children"`
}

func Tree(r *web.Request) *web.Response {
	var q treeQuery
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	all, err := model.Query[models.Category]().
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byParent := map[int64][]models.Category{}
	for _, c := range all {
		var pid int64
		if c.ParentID != nil {
			pid = *c.ParentID
		}
		byParent[pid] = append(byParent[pid], c)
	}

	maxDepth := -1
	if q.MaxDepth != nil {
		maxDepth = *q.MaxDepth
	}

	var rootID int64
	if q.RootID != nil {
		rootID = *q.RootID
	}

	tree := buildTree(byParent, rootID, 1, maxDepth)

	return web.JSON(tree)
}

func buildTree(byParent map[int64][]models.Category, parentID int64, depth, maxDepth int) []treeNode {
	children := byParent[parentID]
	if len(children) == 0 {
		return []treeNode{}
	}

	nodes := make([]treeNode, len(children))
	for i, c := range children {
		nodes[i] = treeNode{
			ID:        c.ID,
			Name:      c.Name,
			Slug:      c.Slug,
			ParentID:  c.ParentID,
			SortOrder: c.SortOrder,
			Children:  []treeNode{},
		}
		if maxDepth < 0 || depth < maxDepth {
			nodes[i].Children = buildTree(byParent, c.ID, depth+1, maxDepth)
		}
	}

	return nodes
}
