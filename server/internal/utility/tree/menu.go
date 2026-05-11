package tree

import (
	"sort"

	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

func BuildMenus(rows []entity.SysBaseMenus) []output.MenuNode {
	nodes := make([]output.MenuNode, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, output.MenuNode{
			Id:         row.Id,
			ParentId:   row.ParentId,
			Path:       row.Path,
			Name:       row.Name,
			Hidden:     row.Hidden == 1,
			Component:  row.Component,
			Sort:       row.Sort,
			ActiveName: row.ActiveName,
			Meta: output.MenuMeta{
				Title:     row.Title,
				Icon:      row.Icon,
				KeepAlive: row.KeepAlive == 1,
			},
			Children: []output.MenuNode{},
		})
	}

	sortMenus(nodes)

	byParent := make(map[uint64][]output.MenuNode, len(nodes))
	for _, node := range nodes {
		byParent[node.ParentId] = append(byParent[node.ParentId], node)
	}

	var attach func(parentID uint64) []output.MenuNode
	attach = func(parentID uint64) []output.MenuNode {
		children := byParent[parentID]
		for i := range children {
			children[i].Children = attach(children[i].Id)
		}
		sortMenus(children)
		return children
	}

	return attach(0)
}

func sortMenus(nodes []output.MenuNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Sort == nodes[j].Sort {
			return nodes[i].Id < nodes[j].Id
		}
		return nodes[i].Sort < nodes[j].Sort
	})
}
