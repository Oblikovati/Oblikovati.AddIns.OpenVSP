// SPDX-License-Identifier: Apache-2.0

// Package vsp3 implements lossless .vsp3 XML import/export, .des/.xddm design
// variable files, and the openvsp.vehicle.v1 canonical .opd envelope (ADR-0009).
package vsp3

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"oblikovati.org/openvsp/openvsp/model"
)

// xmlNode is a generic lossless XML DOM node used to round-trip unknown
// OpenVSP XML subtrees without data loss.
type xmlNode struct {
	Name     xml.Name
	Attrs    []xml.Attr
	Text     string
	Children []*xmlNode
}

// ReadVSP3 parses an OpenVSP .vsp3 XML stream into a Vehicle while preserving
// unknown XML elements in ExtraXML for lossless round-tripping.
//
//	v, err := vsp3.ReadVSP3(file)
func ReadVSP3(r io.Reader) (*model.Vehicle, error) {
	root, err := parseXMLTree(r)
	if err != nil {
		return nil, fmt.Errorf("vsp3: parse XML: %w", err)
	}
	if root.Name.Local != "Vsp_Geometry" {
		return nil, fmt.Errorf("vsp3: root element %q, expected Vsp_Geometry", root.Name.Local)
	}
	veh := model.NewVehicle("VEHICLE", "Vehicle", model.UnitM)
	if verNode := root.child("Version"); verNode != nil {
		if ver, err := strconv.Atoi(strings.TrimSpace(verNode.Text)); err == nil {
			veh.Version = ver
		}
	}
	if vNode := root.child("Vehicle"); vNode != nil {
		parseVehicleNode(vNode, veh)
	}
	if sNode := root.child("SetNames"); sNode != nil {
		parseSetNames(sNode, veh)
	}
	if raw, err := encodeXMLNode(root); err == nil {
		veh.ExtraXML = raw
	}
	return veh, nil
}

// WriteVSP3 serializes a Vehicle back to OpenVSP .vsp3 XML format.
// When ExtraXML is present, updated parameter values are patched in place so
// unknown upstream subtrees round-trip losslessly.
//
//	err := vsp3.WriteVSP3(&buf, vehicle)
func WriteVSP3(w io.Writer, v *model.Vehicle) error {
	if len(v.ExtraXML) > 0 {
		root, err := parseXMLTree(bytes.NewReader(v.ExtraXML))
		if err == nil {
			patchParmsInTree(root, v)
			out, encErr := encodeXMLNode(root)
			if encErr != nil {
				return encErr
			}
			_, err = w.Write(out)
			return err
		}
	}
	root := buildFreshVSP3Tree(v)
	out, err := encodeXMLNode(root)
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

func parseVehicleNode(vNode *xmlNode, veh *model.Vehicle) {
	if pc := vNode.child("ParmContainer"); pc != nil {
		veh.Parms = parseParmContainer(pc)
		veh.ID = veh.Parms.ID
		veh.Name = veh.Parms.Name
		if u, ok := veh.Parms.Get("ExportFlag", "LenUnit"); ok {
			if parsed, err := model.ParseVehicleUnit(strconv.Itoa(u.IntValue())); err == nil {
				veh.Unit = parsed
			}
		}
	}
	for _, gNode := range vNode.children("Geom") {
		veh.AddComponent(parseGeomNode(gNode))
	}
}

func parseGeomNode(gNode *xmlNode) *model.Component {
	comp := &model.Component{
		TypeName: "Custom",
		Parms:    model.NewParmContainer("", ""),
	}
	if pc := gNode.child("ParmContainer"); pc != nil {
		comp.Parms = parseParmContainer(pc)
		comp.ID = comp.Parms.ID
		comp.Name = comp.Parms.Name
	}
	if gb := gNode.child("GeomBase"); gb != nil {
		parseGeomBase(gb, comp)
	}
	if ssParent := gNode.child("SubSurfaces"); ssParent != nil {
		for _, ssNode := range ssParent.children("SubSurface") {
			comp.SubSurfaces = append(comp.SubSurfaces, parseSubSurfaceNode(ssNode))
		}
	}
	return comp
}

func parseGeomBase(gb *xmlNode, comp *model.Component) {
	if tn := gb.child("TypeName"); tn != nil && strings.TrimSpace(tn.Text) != "" {
		comp.TypeName = strings.TrimSpace(tn.Text)
	}
	if pid := gb.child("ParentID"); pid != nil {
		id := strings.TrimSpace(pid.Text)
		if id != "NONE" {
			comp.ParentID = id
		}
	}
	if sf := gb.child("Set_Flags"); sf != nil {
		for _, tok := range strings.Split(strings.TrimSpace(sf.Text), ",") {
			tok = strings.TrimSpace(tok)
			comp.SetFlags = append(comp.SetFlags, tok == "1")
		}
	}
}

func parseSubSurfaceNode(ssNode *xmlNode) *model.SubSurfaceSpec {
	spec := &model.SubSurfaceSpec{
		Parms: model.NewParmContainer("", ""),
	}
	if pc := ssNode.child("ParmContainer"); pc != nil {
		spec.Parms = parseParmContainer(pc)
		spec.ID = spec.Parms.ID
		spec.Name = spec.Parms.Name
	}
	if tn := ssNode.child("SubSurfaceInfo"); tn != nil {
		if t := tn.child("Type"); t != nil {
			spec.TypeName = strings.TrimSpace(t.Text)
		}
	}
	return spec
}

func parseParmContainer(pc *xmlNode) *model.ParmContainer {
	id := ""
	name := ""
	if n := pc.child("ID"); n != nil {
		id = strings.TrimSpace(n.Text)
	}
	if n := pc.child("Name"); n != nil {
		name = strings.TrimSpace(n.Text)
	}
	container := model.NewParmContainer(id, name)
	for _, grp := range pc.Children {
		if grp.Name.Local == "ID" || grp.Name.Local == "Name" {
			continue
		}
		parseParmGroup(grp, container)
	}
	return container
}

func parseParmGroup(grp *xmlNode, container *model.ParmContainer) {
	for _, pNode := range grp.Children {
		pid := pNode.attr("ID")
		rawVal := pNode.attr("Value")
		if pid == "" && rawVal == "" {
			continue
		}
		val, err := strconv.ParseFloat(rawVal, 64)
		if err != nil {
			continue
		}
		p := &model.AerospaceParameter{
			ID:          pid,
			ContainerID: container.ID,
			Group:       grp.Name.Local,
			Name:        pNode.Name.Local,
			Kind:        model.ParmDouble,
			Value:       val,
		}
		container.Add(p)
	}
}

func parseSetNames(sNode *xmlNode, veh *model.Vehicle) {
	var sets []*model.ComponentSet
	for i, child := range sNode.Children {
		sets = append(sets, &model.ComponentSet{
			Index: i,
			Name:  strings.TrimSpace(child.Text),
		})
	}
	if len(sets) > 0 {
		veh.Sets = sets
	}
}

func patchParmsInTree(node *xmlNode, veh *model.Vehicle) {
	if pid := node.attr("ID"); pid != "" && node.hasAttr("Value") {
		if p, ok := veh.FindParm(pid); ok {
			node.setAttr("Value", strconv.FormatFloat(p.Value, 'e', 18, 64))
		}
	}
	for _, ch := range node.Children {
		patchParmsInTree(ch, veh)
	}
}

func buildFreshVSP3Tree(v *model.Vehicle) *xmlNode {
	root := &xmlNode{Name: xml.Name{Local: "Vsp_Geometry"}}
	root.Children = append(root.Children, &xmlNode{
		Name: xml.Name{Local: "Version"},
		Text: strconv.Itoa(v.Version),
	})
	vNode := &xmlNode{Name: xml.Name{Local: "Vehicle"}}
	vNode.Children = append(vNode.Children, buildParmContainerNode(v.Parms))
	for _, c := range v.Components {
		vNode.Children = append(vNode.Children, buildGeomNode(c))
	}
	root.Children = append(root.Children, vNode)
	root.Children = append(root.Children, buildSetNamesNode(v.Sets))
	return root
}

func buildGeomNode(c *model.Component) *xmlNode {
	g := &xmlNode{Name: xml.Name{Local: "Geom"}}
	g.Children = append(g.Children, buildParmContainerNode(c.Parms))
	gb := &xmlNode{Name: xml.Name{Local: "GeomBase"}}
	gb.Children = append(gb.Children, &xmlNode{Name: xml.Name{Local: "TypeName"}, Text: c.TypeName})
	pid := c.ParentID
	if pid == "" {
		pid = "NONE"
	}
	gb.Children = append(gb.Children, &xmlNode{Name: xml.Name{Local: "ParentID"}, Text: pid})
	g.Children = append(g.Children, gb)
	return g
}

func buildParmContainerNode(pc *model.ParmContainer) *xmlNode {
	n := &xmlNode{Name: xml.Name{Local: "ParmContainer"}}
	if pc == nil {
		return n
	}
	n.Children = append(n.Children,
		&xmlNode{Name: xml.Name{Local: "ID"}, Text: pc.ID},
		&xmlNode{Name: xml.Name{Local: "Name"}, Text: pc.Name},
	)
	groups := make(map[string]*xmlNode)
	for _, id := range pc.Order {
		p := pc.ByID[id]
		if p == nil {
			continue
		}
		grp, ok := groups[p.Group]
		if !ok {
			grp = &xmlNode{Name: xml.Name{Local: p.Group}}
			groups[p.Group] = grp
			n.Children = append(n.Children, grp)
		}
		grp.Children = append(grp.Children, &xmlNode{
			Name: xml.Name{Local: p.Name},
			Attrs: []xml.Attr{
				{Name: xml.Name{Local: "Value"}, Value: strconv.FormatFloat(p.Value, 'e', 18, 64)},
				{Name: xml.Name{Local: "ID"}, Value: p.ID},
			},
		})
	}
	return n
}

func buildSetNamesNode(sets []*model.ComponentSet) *xmlNode {
	n := &xmlNode{Name: xml.Name{Local: "SetNames"}}
	for i, s := range sets {
		n.Children = append(n.Children, &xmlNode{
			Name: xml.Name{Local: fmt.Sprintf("Set_%d", i)},
			Text: s.Name,
		})
	}
	return n
}

func parseXMLTree(r io.Reader) (*xmlNode, error) {
	dec := xml.NewDecoder(r)
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		stack, root = stepXMLToken(tok, stack, root)
	}
	if root == nil {
		return nil, fmt.Errorf("empty XML document")
	}
	return root, nil
}

func stepXMLToken(tok xml.Token, stack []*xmlNode, root *xmlNode) ([]*xmlNode, *xmlNode) {
	switch t := tok.(type) {
	case xml.StartElement:
		node := &xmlNode{Name: t.Name, Attrs: append([]xml.Attr(nil), t.Attr...)}
		if len(stack) > 0 {
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, node)
		} else {
			root = node
		}
		stack = append(stack, node)
	case xml.EndElement:
		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
	case xml.CharData:
		if len(stack) > 0 {
			stack[len(stack)-1].Text += string(t)
		}
	}
	return stack, root
}

func encodeXMLNode(root *xmlNode) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	if err := writeXMLNode(enc, root); err != nil {
		return nil, err
	}
	if err := enc.Flush(); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

func writeXMLNode(enc *xml.Encoder, n *xmlNode) error {
	start := xml.StartElement{Name: n.Name, Attr: n.Attrs}
	if err := enc.EncodeToken(start); err != nil {
		return err
	}
	if len(n.Children) == 0 && n.Text != "" {
		if err := enc.EncodeToken(xml.CharData(n.Text)); err != nil {
			return err
		}
	}
	for _, ch := range n.Children {
		if err := writeXMLNode(enc, ch); err != nil {
			return err
		}
	}
	return enc.EncodeToken(start.End())
}

func (n *xmlNode) child(local string) *xmlNode {
	for _, ch := range n.Children {
		if ch.Name.Local == local {
			return ch
		}
	}
	return nil
}

func (n *xmlNode) children(local string) []*xmlNode {
	var out []*xmlNode
	for _, ch := range n.Children {
		if ch.Name.Local == local {
			out = append(out, ch)
		}
	}
	return out
}

func (n *xmlNode) attr(local string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func (n *xmlNode) hasAttr(local string) bool {
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			return true
		}
	}
	return false
}

func (n *xmlNode) setAttr(local, val string) {
	for i := range n.Attrs {
		if n.Attrs[i].Name.Local == local {
			n.Attrs[i].Value = val
			return
		}
	}
	n.Attrs = append(n.Attrs, xml.Attr{Name: xml.Name{Local: local}, Value: val})
}
