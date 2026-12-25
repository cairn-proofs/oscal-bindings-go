// Copyright 2026 Always August, LLC
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package oscal

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cairn-proofs/oscal-bindings-go/internal/oscalerr"
)

// DocumentBody is the body of an OSCAL document: the value that a document wrapper holds under the key of its document
// type. Exactly eight types implement it, which are the pointer types *[Catalog], *[Profile], *[ComponentDefinition],
// *[SystemSecurityPlan], *[AssessmentPlan], *[AssessmentResults], *[PlanOfActionAndMilestones] and
// *[MappingCollection]. The interface is sealed, so no other package can add a type to it [FOP-002].
type DocumentBody interface{ isDocumentBody() }

func (*AssessmentPlan) isDocumentBody() {}

func (*AssessmentResults) isDocumentBody() {}

func (*Catalog) isDocumentBody() {}

func (*ComponentDefinition) isDocumentBody() {}

func (*MappingCollection) isDocumentBody() {}

func (*PlanOfActionAndMilestones) isDocumentBody() {}

func (*Profile) isDocumentBody() {}

func (*SystemSecurityPlan) isDocumentBody() {}

// Facade gives one set of accessors over any of the eight OSCAL document types, so that a caller reads the common fields
// with no type switch [FOP-001]. Build it with [NewFacade], [ParseFacade], [ParseFacadeString] or [ParseFacadeFile]. A
// facade keeps the wrapper that it wraps, and reads it at each call, so a change to the wrapper shows in the next call.
//
// The zero Facade and a nil *Facade hold no document. Each method panics for them [FOP-006].
type Facade struct {
	doc OscalDocument
}

// NewFacade wraps doc, which is one of the eight document wrappers, such as the result of [Parse] [FOP-001]. It returns
// a nil facade and an error with no category when doc is nil, or is a nil pointer to a wrapper. This is the only error
// that a facade reports for a wrapper, so the accessors of the facade never fail for it.
func NewFacade(doc OscalDocument) (*Facade, error) {
	if !holdsDocument(doc) {
		return nil, errors.New("oscal: NewFacade needs a document, and received nil")
	}
	return &Facade{doc: doc}, nil
}

// holdsDocument reports whether doc is a non-nil pointer to one of the eight wrappers.
func holdsDocument(doc OscalDocument) bool {
	switch d := doc.(type) {
	case *AssessmentPlanDocument:
		return d != nil
	case *AssessmentResultsDocument:
		return d != nil
	case *CatalogDocument:
		return d != nil
	case *ComponentDefinitionDocument:
		return d != nil
	case *MappingCollectionDocument:
		return d != nil
	case *PlanOfActionAndMilestonesDocument:
		return d != nil
	case *ProfileDocument:
		return d != nil
	case *SystemSecurityPlanDocument:
		return d != nil
	}
	return false
}

// ParseFacade runs [Parse] on data, and wraps the document as [NewFacade] does [FOP-003]. It returns the error of Parse
// with no change, with a nil facade. The error is an *[Error] in the category [ErrParse] for data that is not a valid
// document.
func ParseFacade(data []byte) (*Facade, error) {
	return facadeOf(Parse(data))
}

// ParseFacadeString runs [ParseString] on text, and wraps the document as [NewFacade] does [FOP-003]. It returns the
// error of ParseString with no change, with a nil facade. The error is an *[Error] in the category [ErrParse] for text
// that is not a valid document.
func ParseFacadeString(text string) (*Facade, error) {
	return facadeOf(ParseString(text))
}

// ParseFacadeFile runs [ParseFile] on path, and wraps the document as [NewFacade] does [FOP-003]. It returns the error
// of ParseFile with no change, with a nil facade. The error is in the category [ErrNotFound] for a path that does not
// exist, in [ErrRead] for a path that cannot be read, and in [ErrParse] for a file that is not a valid document.
func ParseFacadeFile(path string) (*Facade, error) {
	return facadeOf(ParseFile(path))
}

func facadeOf(doc OscalDocument, err error) (*Facade, error) {
	if err != nil {
		return nil, err
	}
	return NewFacade(doc)
}

// Wrapper returns the document wrapper that the facade wraps, as [NewFacade] received it [FOP-001].
func (f *Facade) Wrapper() OscalDocument {
	return f.document()
}

// Body returns a pointer to the body in the wrapper [FOP-002]. The pointer aliases the wrapper: a change through it
// changes the document.
func (f *Facade) Body() DocumentBody {
	body, _, _ := f.parts()
	return body
}

// Metadata returns a pointer to the metadata of the body [FOP-002]. The pointer aliases the wrapper: a change through it
// changes the document.
func (f *Facade) Metadata() *Metadata {
	_, meta, _ := f.parts()
	return meta
}

// OSCALVersion returns the oscal-version of the metadata of the document [FOP-002].
func (f *Facade) OSCALVersion() string {
	_, meta, _ := f.parts()
	return meta.OscalVersion
}

// UUID returns the uuid of the body of the document [FOP-002].
func (f *Facade) UUID() string {
	_, _, uuid := f.parts()
	return uuid
}

// document returns the wrapper, and panics for a facade that holds none [FOP-006].
func (f *Facade) document() OscalDocument {
	if f == nil || f.doc == nil {
		panic("oscal: a Facade holds no document; build it with NewFacade, ParseFacade, ParseFacadeString or ParseFacadeFile")
	}
	return f.doc
}

// parts returns the body, the metadata and the uuid of the wrapper.
func (f *Facade) parts() (DocumentBody, *Metadata, string) {
	switch d := f.document().(type) {
	case *AssessmentPlanDocument:
		return &d.AssessmentPlan, &d.AssessmentPlan.Metadata, d.AssessmentPlan.Uuid
	case *AssessmentResultsDocument:
		return &d.AssessmentResults, &d.AssessmentResults.Metadata, d.AssessmentResults.Uuid
	case *CatalogDocument:
		return &d.Catalog, &d.Catalog.Metadata, d.Catalog.Uuid
	case *ComponentDefinitionDocument:
		return &d.ComponentDefinition, &d.ComponentDefinition.Metadata, d.ComponentDefinition.Uuid
	case *MappingCollectionDocument:
		return &d.MappingCollection, &d.MappingCollection.Metadata, d.MappingCollection.Uuid
	case *PlanOfActionAndMilestonesDocument:
		return &d.PlanOfActionAndMilestones, &d.PlanOfActionAndMilestones.Metadata, d.PlanOfActionAndMilestones.Uuid
	case *ProfileDocument:
		return &d.Profile, &d.Profile.Metadata, d.Profile.Uuid
	case *SystemSecurityPlanDocument:
		return &d.SystemSecurityPlan, &d.SystemSecurityPlan.Metadata, d.SystemSecurityPlan.Uuid
	}
	panic(fmt.Sprintf("oscal: a Facade holds %T, which is not a document wrapper", f.doc))
}

// AssessmentPeriod returns the start and the end of the assessment period of an Assessment Plan or of Assessment Results
// [FOP-004].
//
// A bound is nil when it is empty, and the two bounds are independent. A non-nil bound is a new pointer to the datetime
// text of the document, with the offset as written, so a change through it does not change the document. The start is
// the earliest start, and the end is the latest end, by instant with all fraction digits [FOP-005]. For Assessment Results,
// one or more results with no end make the end nil (item 2). For a tie, the first value in document order wins. The values
// are:
//
//  1. For an Assessment Plan: the timing of each task, nested tasks included, in document order. An on-date is a start and
//     an end. A within-date-range gives its start and its end. At-frequency timing and no timing give nothing.
//  2. For Assessment Results: the start of each result, and its end when it has one. The end is nil when one or more
//     results have no end, and is the latest end when each result has one.
//
// The method returns these errors, and nil bounds with each of them:
//
//  1. The wrapper is not an Assessment Plan or Assessment Results: an *[Error] in the category [ErrAccess].
//  2. A value is not a datetime that this method can read, which only a document that a caller builds in Go can hold: an
//     error with no category, whose message names the value.
func (f *Facade) AssessmentPeriod() (start, end *string, err error) {
	var w periodWalk
	switch d := f.document().(type) {
	case *AssessmentPlanDocument:
		err = w.tasks(d.AssessmentPlan.Tasks)
	case *AssessmentResultsDocument:
		for i := range d.AssessmentResults.Results {
			r := &d.AssessmentResults.Results[i]
			if err = w.add(r.Start, true); err != nil {
				break
			}
			if r.End != nil {
				if err = w.add(*r.End, false); err != nil {
					break
				}
			} else {
				w.open = true
			}
		}
	default:
		return nil, nil, oscalerr.NewAccessError(fmt.Sprintf(
			"the assessment period needs an Assessment Plan or Assessment Results, and the document is %s", documentName(d)))
	}
	if err != nil {
		return nil, nil, err
	}
	if w.start != nil {
		s := w.start.text
		start = &s
	}
	if w.end != nil && !w.open {
		e := w.end.text
		end = &e
	}
	return start, end, nil
}

// documentName gives the key of the document type of a wrapper, for a message.
func documentName(doc OscalDocument) string {
	switch doc.(type) {
	case *CatalogDocument:
		return "a catalog"
	case *ProfileDocument:
		return "a profile"
	case *ComponentDefinitionDocument:
		return "a component definition"
	case *SystemSecurityPlanDocument:
		return "a system security plan"
	case *PlanOfActionAndMilestonesDocument:
		return "a plan of action and milestones"
	case *MappingCollectionDocument:
		return "a mapping collection"
	}
	return fmt.Sprintf("%T", doc)
}

// periodWalk holds the current bounds of a walk over the values of a document.
type periodWalk struct {
	start, end *datetime
	// open reports whether a result of Assessment Results has no end. The end of the period is nil when open is true.
	open bool
}

// tasks reads the timing of each task before the nested tasks of that task.
func (w *periodWalk) tasks(tasks []Task) error {
	for i := range tasks {
		var err error
		switch timing := tasks[i].Timing.(type) {
		case *TaskTimingWithOnDate:
			if timing == nil {
				break
			}
			if err = w.add(timing.OnDate.Date, true); err == nil {
				err = w.add(timing.OnDate.Date, false)
			}
		case *TaskTimingWithDateRange:
			if timing == nil {
				break
			}
			if err = w.add(timing.WithinDateRange.Start, true); err == nil {
				err = w.add(timing.WithinDateRange.End, false)
			}
		}
		if err == nil {
			err = w.tasks(tasks[i].Tasks)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// add reads text and offers it as a start or as an end. A tie keeps the current bound.
func (w *periodWalk) add(text string, asStart bool) error {
	v, err := parseDatetime(text)
	if err != nil {
		return err
	}
	if asStart {
		if w.start == nil || v.before(w.start) {
			w.start = &v
		}
	} else if w.end == nil || w.end.before(&v) {
		w.end = &v
	}
	return nil
}

// datetime is a datetime of the document, cut for the comparison [FOP-005]. The field instant is the value to the second,
// and fraction holds the digits after the point.
type datetime struct {
	text     string
	instant  time.Time
	fraction string
}

// parseDatetime cuts text into the first 19 characters, the fraction digits and the offset. The first 19 characters
// joined to the offset go to time.Parse, which drops the digits after the ninth, so the fraction is kept as text.
func parseDatetime(text string) (datetime, error) {
	bad := func() (datetime, error) {
		return datetime{}, fmt.Errorf("oscal: %q is not a datetime that the assessment period can read", text)
	}
	const secondEnd = len("2006-01-02T15:04:05")
	if len(text) < secondEnd {
		return bad()
	}
	rest := text[secondEnd:]
	fraction := ""
	if strings.HasPrefix(rest, ".") {
		digits := 0
		for digits < len(rest)-1 && rest[1+digits] >= '0' && rest[1+digits] <= '9' {
			digits++
		}
		if digits == 0 {
			return bad()
		}
		fraction = rest[1 : 1+digits]
		rest = rest[1+digits:]
	}
	if rest == "" || !strings.ContainsRune("Z+-", rune(rest[0])) {
		return bad()
	}
	instant, err := time.Parse(time.RFC3339, text[:secondEnd]+rest)
	if err != nil {
		return bad()
	}
	return datetime{text: text, instant: instant, fraction: fraction}, nil
}

// before reports whether a is earlier than b. The instants compare first, and the fractions then compare as digits, with
// zeros added at the right of the shorter one.
func (a *datetime) before(b *datetime) bool {
	if !a.instant.Equal(b.instant) {
		return a.instant.Before(b.instant)
	}
	width := max(len(a.fraction), len(b.fraction))
	return pad(a.fraction, width) < pad(b.fraction, width)
}

func pad(digits string, width int) string {
	return digits + strings.Repeat("0", width-len(digits))
}
