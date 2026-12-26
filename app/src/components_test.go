package main

import "gofront/dom"
import "strings"
import "testing"

// mountTempl renders a templ component into a detached container (jsdom).
func mountTempl(node gom.Node) dom.Element {
	container := document.createElement("div")
	node.Mount(container, nil)
	return container
}

func TestBlogPostCardMount(t *testing.T) {
	post := BlogPost{Title: "Hello", Date: "2026-01-02", Excerpt: "Intro", Href: "/blog/hello", Tags: []string{"go", "web"}}
	c := mountTempl(BlogPostCard(post))

	card := c.querySelector("article.blog-post-card")
	if card == nil {
		t.Fatal("expected article.blog-post-card")
	}
	if card.getAttribute("data-href") != "/blog/hello" || card.getAttribute("data-action") != "open-post" {
		t.Errorf("unexpected card attributes")
	}
	if card.hasAttribute("tabindex") {
		t.Errorf("card must not be a tab stop; its title link already is")
	}
	link := card.querySelector("h2 a")
	if link == nil || link.getAttribute("href") != "/blog/hello" || link.textContent != "Hello" {
		t.Errorf("expected title link to /blog/hello")
	}
	if card.querySelectorAll("[data-search-tag]").length != 2 {
		t.Errorf("expected 2 tag spans")
	}
	if card.querySelector("svg.icon-calendar") == nil {
		t.Errorf("expected inline calendar icon")
	}
}

func TestPaginationMount(t *testing.T) {
	c := mountTempl(Pagination(1, 3))
	items := c.querySelectorAll("li.page-item")
	if items.length != 7 {
		t.Fatalf("expected 7 page items, got %d", items.length)
	}
	if !strings.Contains(items.item(0).(dom.Element).className, "disabled") || !strings.Contains(items.item(1).(dom.Element).className, "disabled") {
		t.Errorf("first/prev should be disabled on page 1")
	}
	if !strings.Contains(items.item(2).(dom.Element).className, "active") {
		t.Errorf("page 1 should be active")
	}
	if strings.Contains(items.item(6).(dom.Element).className, "disabled") {
		t.Errorf("last should be enabled on page 1 of 3")
	}
	if items.item(4).(dom.Element).querySelector("a").getAttribute("href") != "/blog/page/3" {
		t.Errorf("expected page 3 href")
	}
}

func TestContactFormFieldsMount(t *testing.T) {
	form := gom.NewSignal(ContactState{ErrEmail: true, StatusText: "Bad email", StatusType: "error", ButtonState: "sending", ButtonDisabled: true})
	c := mountTempl(ContactFormFields(form))

	email := c.querySelector("#contact-email")
	if email.className != "error" || email.getAttribute("aria-invalid") != "true" {
		t.Errorf("expected email marked invalid")
	}
	if c.querySelector("#contact-name").getAttribute("aria-invalid") != "false" {
		t.Errorf("expected name aria-invalid=false")
	}
	if !strings.Contains(c.querySelector("#contact-status").className, "error") {
		t.Errorf("expected error status class")
	}
	if c.querySelector("#contact-status").textContent != "Bad email" {
		t.Errorf("expected error status text")
	}
	btn := c.querySelector("#contact-submit")
	if !btn.hasAttribute("disabled") {
		t.Errorf("expected disabled?= to set the disabled attribute")
	}

	// Updating the signal mutates error classes, status, and submit state in place.
	form.Set(ContactState{ButtonState: "send", StatusText: "Sent!", StatusType: "success"})
	if email.className != "" || email.getAttribute("aria-invalid") != "false" {
		t.Errorf("expected email error cleared in place")
	}
	if !strings.Contains(c.querySelector("#contact-status").className, "success") {
		t.Errorf("expected success status class")
	}
	if c.querySelector("#contact-status").textContent != "Sent!" {
		t.Errorf("expected success status text")
	}
	if btn.hasAttribute("disabled") {
		t.Errorf("expected enabled submit button after signal update")
	}
}

func TestNavbarMount(t *testing.T) {
	cfg := SiteConfig{Title: "Site", Social: []SocialLink{{Icon: "github", Href: "https://github.com/x", Target: "_blank", Rel: "noopener"}}}
	cfg.Search.Enabled = true
	pages := []NavPage{{ID: "about", Title: "About", ShowInNav: true, Href: "/page/about"}, {ID: "hidden", Title: "Hidden", Href: "/page/hidden"}}
	projs := []Project{{ID: "p1", Title: "P1", Href: "/project/p1"}}
	r := gom.NewSignal(RouteMatch{Kind: RoutePage, Param: "about"})
	dropdownOpen := gom.NewSignal(false)
	mobileOpen := gom.NewSignal(true)

	c := mountTempl(Navbar(r, pages, projs, dropdownOpen, mobileOpen, cfg))

	if c.querySelector(".navbar-brand").textContent != "Site" {
		t.Errorf("expected brand title")
	}
	if !strings.Contains(c.querySelector(".navbar-collapse").className, "show") {
		t.Errorf("expected collapse open")
	}
	if c.querySelector(".navbar-toggle").getAttribute("aria-expanded") != "true" {
		t.Errorf("expected aria-expanded=true")
	}
	about := c.querySelector("a[href=\"/page/about\"]")
	if about == nil || !strings.Contains(about.className, "active") {
		t.Errorf("expected active about link")
	}
	if c.querySelector("a[href=\"/page/hidden\"]") != nil {
		t.Errorf("pages with ShowInNav=false must not render")
	}
	if c.querySelector("#projects-dropdown a[href=\"/project/p1\"]") == nil {
		t.Errorf("expected project dropdown item")
	}
	if c.querySelector("#search-toggle") == nil || c.querySelector("#email-toggle") != nil {
		t.Errorf("expected search button only (EmailJS disabled)")
	}
	if c.querySelector("a[href=\"https://github.com/x\"] svg.icon-github") == nil {
		t.Errorf("expected social github icon")
	}

	// Signal updates mutate classes and aria-expanded in place without remounting.
	mobileOpen.Set(false)
	if strings.Contains(c.querySelector(".navbar-collapse").className, "show") {
		t.Errorf("expected collapse closed after mobileOpen.Set(false)")
	}
	if c.querySelector(".navbar-toggle").getAttribute("aria-expanded") != "false" {
		t.Errorf("expected aria-expanded=false after mobileOpen.Set(false)")
	}

	dropdownOpen.Set(true)
	if !strings.Contains(c.querySelector(".dropdown").className, "show") {
		t.Errorf("expected dropdown open after dropdownOpen.Set(true)")
	}
	if c.querySelector(".dropdown-toggle").getAttribute("aria-expanded") != "true" {
		t.Errorf("expected dropdown aria-expanded=true")
	}

	r.Set(RouteMatch{Kind: RouteProject, Param: "p1"})
	if strings.Contains(about.className, "active") {
		t.Errorf("expected about link inactive after route change")
	}
	if !strings.Contains(c.querySelector("#projects-dropdown a[href=\"/project/p1\"]").className, "active") {
		t.Errorf("expected project link active after route change")
	}
}

func TestModalsReactToSignals(t *testing.T) {
	searchOpenSig := gom.NewSignal(false)
	querySig := gom.NewSignal("")
	selectedSig := gom.NewSignal(-1)
	sc := mountTempl(SearchModal(searchOpenSig, querySig, []SearchResultItem{}, selectedSig, "Search..."))

	if strings.Contains(sc.querySelector("#search-page").className, "show") {
		t.Errorf("expected search modal hidden initially")
	}
	searchOpenSig.Set(true)
	if !strings.Contains(sc.querySelector("#search-page").className, "show") {
		t.Errorf("expected search modal visible after searchOpenSig.Set(true)")
	}
	if strings.Contains(sc.querySelector("#search-page-clear").className, "show") {
		t.Errorf("expected clear button hidden when query is empty")
	}
	querySig.Set("go")
	if !strings.Contains(sc.querySelector("#search-page-clear").className, "show") {
		t.Errorf("expected clear button visible when query is non-empty")
	}

	contactOpenSig := gom.NewSignal(false)
	contactFormSig := gom.NewSignal(ContactState{ButtonState: "send"})
	cc := mountTempl(ContactModal(contactOpenSig, contactFormSig))
	if strings.Contains(cc.querySelector("#contact-modal").className, "show") {
		t.Errorf("expected contact modal hidden initially")
	}
	contactOpenSig.Set(true)
	if !strings.Contains(cc.querySelector("#contact-modal").className, "show") {
		t.Errorf("expected contact modal visible after contactOpenSig.Set(true)")
	}
}

func TestSearchResultsListMount(t *testing.T) {
	empty := mountTempl(SearchResultsList([]SearchResultItem{}, "zzz", gom.NewSignal(-1)))
	if empty.querySelector(".search-no-results") == nil {
		t.Errorf("expected no-results block for a non-empty query")
	}

	idle := mountTempl(SearchResultsList([]SearchResultItem{}, "", gom.NewSignal(-1)))
	if idle.children.length != 0 {
		t.Errorf("expected nothing rendered for empty query")
	}

	results := []SearchResultItem{
		{ID: "a", Title: "Go & Web", Description: "desc", Tags: []string{"go"}, ItemType: "project", Url: "/project/a"},
		{ID: "b", Title: "Second Item", Description: "desc2", Tags: []string{"go"}, ItemType: "blog", Url: "/blog/b"},
	}
	selected := gom.NewSignal(0)
	c := mountTempl(SearchResultsList(results, "go", selected))
	items := c.querySelectorAll(".search-result-item")
	if items.length != 2 {
		t.Fatalf("expected 2 results, got %d", items.length)
	}
	first := items.item(0).(dom.Element)
	second := items.item(1).(dom.Element)
	if !strings.Contains(first.className, "selected") || strings.Contains(second.className, "selected") {
		t.Errorf("expected only first result to have selected class")
	}
	title := c.querySelector(".blog-post-title a")
	if title == nil || title.getAttribute("href") != "/project/a" {
		t.Fatalf("expected result link")
	}
	if title.querySelector("mark") == nil || !strings.Contains(title.innerHTML, "&amp;") {
		t.Errorf("expected highlighted, escaped title; got %q", title.innerHTML)
	}

	// Updating the selection signal moves .selected in place without remounting.
	selected.Set(1)
	if strings.Contains(first.className, "selected") || !strings.Contains(second.className, "selected") {
		t.Errorf("expected selection to move to second result in place")
	}
}

func TestFooterMount(t *testing.T) {
	c := mountTempl(Footer(2026, "Luuk"))
	footer := c.querySelector("footer")
	if footer == nil {
		t.Fatal("expected footer element")
	}
	want := "© 2026 Luuk. footer.rights."
	if got := strings.TrimSpace(string(footer.textContent)); got != want {
		t.Errorf("footer text = %q, want %q", got, want)
	}
}

func TestBlogPostViewMount(t *testing.T) {
	v := newViewState()
	v.Post = BlogPost{Title: "T", Date: "2026-01-01", Tags: []string{}}
	v.HTML = "<h2 id=\"a\">A</h2><p>body</p>"
	v.TOC = []TOCItem{{ID: "a", Text: "A", Level: 2}, {ID: "b", Text: "B", Level: 3}}
	v.HasNext = true
	v.NextPost = BlogPost{Title: "N", Href: "/blog/n", Tags: []string{}}

	c := mountTempl(BlogPostView(v, true))
	if c.querySelector(".markdown-body h2#a") == nil {
		t.Errorf("expected raw HTML injected")
	}
	if c.querySelectorAll(".blog-toc-item").length != 2 {
		t.Errorf("expected 2 TOC items")
	}
	if c.querySelector(".blog-nav-prev") != nil || c.querySelector(".blog-nav-next[href=\"/blog/n\"]") == nil {
		t.Errorf("expected only a next link")
	}
	if c.querySelector(".giscus-container") == nil {
		t.Errorf("expected comments container")
	}

	nf := newViewState()
	nf.Status = LoadNotFound
	if mountTempl(BlogPostView(nf, false)).querySelector(".error-message") == nil {
		t.Errorf("expected not-found message")
	}
}

func TestProjectsDropdownHoverState(t *testing.T) {
	defer closeProjectsDropdown()
	closeProjectsDropdown()

	// Hover preview opens and leaving closes it.
	openProjectsDropdownOnHover()
	if !projectsDropdownOpen.Get() || !projectsDropdownHoverPreview {
		t.Fatalf("expected dropdown open in hover-preview mode")
	}
	closeProjectsDropdownOnHoverLeave()
	if projectsDropdownOpen.Get() || projectsDropdownHoverPreview {
		t.Fatalf("expected hover-preview dropdown to close on leave")
	}

	// Clicking while previewing pins it open instead of closing.
	openProjectsDropdownOnHover()
	toggleProjectsDropdown()
	if !projectsDropdownOpen.Get() || projectsDropdownHoverPreview {
		t.Fatalf("expected click during hover preview to pin dropdown open")
	}
	closeProjectsDropdownOnHoverLeave()
	if !projectsDropdownOpen.Get() {
		t.Fatalf("expected pinned dropdown to stay open on leave")
	}
	toggleProjectsDropdown()
	if projectsDropdownOpen.Get() || projectsDropdownHoverPreview {
		t.Fatalf("expected second click to close pinned dropdown")
	}

	// Pinned open is unaffected by hover enter/leave.
	toggleProjectsDropdown()
	if !projectsDropdownOpen.Get() || projectsDropdownHoverPreview {
		t.Fatalf("expected click to open dropdown in pinned mode")
	}
	openProjectsDropdownOnHover()
	if projectsDropdownHoverPreview {
		t.Fatalf("expected hover enter not to downgrade pinned dropdown to preview")
	}
	closeProjectsDropdownOnHoverLeave()
	if !projectsDropdownOpen.Get() {
		t.Fatalf("expected pinned dropdown to stay open after hover enter/leave")
	}

	// resetOverlays clears both open and hover-preview flags.
	closeProjectsDropdown()
	openProjectsDropdownOnHover()
	resetOverlays()
	if projectsDropdownOpen.Get() || projectsDropdownHoverPreview {
		t.Fatalf("expected resetOverlays to clear dropdown open and hover-preview state")
	}
}
