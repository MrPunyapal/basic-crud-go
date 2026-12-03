package posts

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"app/models"
	"app/resources/locales"
	"app/uploads"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type Filters struct {
	Search            string
	Published         bool
	SortBy, Direction string
}
type SortLinks struct{ Title, IsFeatured, CreatedAt string }
type PageInfo struct {
	Page, LastPage, From, To, Total int
	Previous, Next                  string
	Links                           []pagination.Link
}
type postListRecord struct {
	ID         int64
	Title      string
	Category   *string `db:"category_title"`
	IsFeatured bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type PostListItem struct {
	ID                   int64
	Title, CategoryTitle string
	CreatedAt, UpdatedAt string
	IsFeatured           bool
	Row                  int
}

type PostDTO struct {
	ID, CategoryID                                                                                       int64
	Title, Slug, Description, Content, Image, CategoryTitle, PublishedAt, CreatedAt, UpdatedAt, ImageURL string
	IsFeatured                                                                                           bool
	Tags                                                                                                 []string
	ContentHTML                                                                                          template.HTML
	Row                                                                                                  int
}
type Data struct {
	Lang, Dir, Query, ReturnTo, Success string
	Labels                              map[string]string
	Post                                *PostDTO
	Posts                               []PostListItem
	Form                                PostDTO
	Categories                          []models.Category
	Tags                                []string
	Errors                              map[string][]string
	Filters                             Filters
	Sort                                SortLinks
	Pagination                          PageInfo
	PublishedURL                        string
}

func lang(r *web.Request) string {
	v := r.CookieValue("locale")
	switch v {
	case "fr", "ar", "hi", "gu":
		return v
	}
	return "en"
}
func base(r *web.Request) Data {
	l := lang(r)
	dir := "ltr"
	if l == "ar" {
		dir = "rtl"
	}
	ret := r.URL.RequestURI()
	d := Data{Lang: l, Dir: dir, Labels: locales.Labels(l), ReturnTo: ret, Query: queryPart(r), Errors: map[string][]string{}, Tags: []string{"Eloquent", "Blade", "Migrations", "Seeding", "Routing", "Controllers", "Middleware", "Requests", "Responses", "Views", "Forms", "Validation", "Mail", "Notifications"}}
	if r.HasSession() {
		d.Success, _ = r.Session().Pull[string]("success")
	}
	return d
}
func queryPart(r *web.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}
func dto(p models.Post) PostDTO {
	x := PostDTO{ID: p.ID, CategoryID: p.CategoryID, Title: p.Title, Slug: p.Slug, Description: p.Description, Content: p.Content, IsFeatured: p.IsFeatured, CreatedAt: p.CreatedAt.Format(time.RFC3339), UpdatedAt: p.UpdatedAt.Format(time.RFC3339)}
	if p.Image != nil {
		x.Image = *p.Image
		x.ImageURL = uploads.PublicURL(*p.Image)
	}
	if p.Category != nil {
		x.CategoryTitle = p.Category.Title
	}
	if p.PublishedAt != nil {
		x.PublishedAt = p.PublishedAt.Format(time.RFC3339)
	}
	if p.Tags != nil {
		x.Tags = p.Tags.V
	}
	return x
}
func Index(r *web.Request) *web.Response {
	d := base(r)
	f := parseFilters(r.URL.Query())
	d.Filters = f
	q := models.QueryPost()
	if f.Search != "" {
		q = q.Where("title", "like", "%"+strings.ReplaceAll(f.Search, "%", "\\%")+"%")
	}
	if f.Published {
		q = q.Where("published_at", "<=", time.Now().UTC())
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
		f.Direction = "desc"
		d.Filters = f
	}
	if f.Direction == "desc" {
		q = q.OrderByDesc(f.SortBy)
	} else {
		q = q.OrderBy(f.SortBy)
	}
	category := models.QueryCategory().Select("title").WhereColumn("categories.id", "=", "posts.category_id")
	p, e := q.OrderByDesc("id").
		Select("id", "title", "is_featured", "created_at", "updated_at").
		SelectSub(category, "category_title").
		Paginate[postListRecord](r, r.Page(10))
	if e != nil {
		return web.Fail(e)
	}
	p = p.WithQueryString()
	links := p.Links()
	d.Pagination = PageInfo{
		Page: p.CurrentPage(), LastPage: p.LastPage(), Total: p.Total(),
		Previous: links[0].URL, Next: links[len(links)-1].URL, Links: links[1 : len(links)-1],
	}
	d.Sort = SortLinks{
		Title:      sortURL(r, "title", f),
		IsFeatured: sortURL(r, "is_featured", f),
		CreatedAt:  sortURL(r, "created_at", f),
	}
	if p.Total() > 0 {
		d.Pagination.From = (p.CurrentPage()-1)*p.PerPage() + 1
		d.Pagination.To = min(p.CurrentPage()*p.PerPage(), p.Total())
	}
	items := p.Items()
	d.Posts = make([]PostListItem, 0, len(items))
	for i, item := range items {
		row := PostListItem{
			ID: item.ID, Title: item.Title, IsFeatured: item.IsFeatured,
			CreatedAt: item.CreatedAt.Format(time.RFC3339), UpdatedAt: item.UpdatedAt.Format(time.RFC3339),
			Row: d.Pagination.From + i,
		}
		if item.Category != nil {
			row.CategoryTitle = *item.Category
		}
		d.Posts = append(d.Posts, row)
	}
	d.PublishedURL = publishedURL(r, f)
	return web.View("posts.index", d)
}

func publishedURL(r *web.Request, filters Filters) string {
	values := url.Values{}
	if filters.Search != "" {
		values.Set("search", filters.Search)
	}
	if rawSort := r.URL.Query().Get("sortBy"); rawSort == "title" || rawSort == "is_featured" || rawSort == "created_at" {
		values.Set("sortBy", rawSort)
		if direction := r.URL.Query().Get("direction"); direction == "asc" || direction == "desc" {
			values.Set("direction", direction)
		}
	}
	if !filters.Published {
		values.Set("published", "1")
	}
	if len(values) == 0 {
		return "/posts"
	}
	return "/posts?" + values.Encode()
}

func sortURL(r *web.Request, column string, current Filters) string {
	values := url.Values{}
	if current.Search != "" {
		values.Set("search", current.Search)
	}
	if current.Published {
		values.Set("published", "1")
	}
	direction := "asc"
	if current.SortBy == column && current.Direction == "asc" {
		direction = "desc"
	}
	values.Set("sortBy", column)
	values.Set("direction", direction)
	return "/posts?" + values.Encode()
}
func parseFilters(v url.Values) Filters {
	f := Filters{Search: strings.TrimSpace(v.Get("search")), SortBy: "created_at", Direction: "desc"}
	switch v.Get("published") {
	case "1", "true", "on":
		f.Published = true
	}
	switch v.Get("sortBy") {
	case "title", "is_featured", "created_at":
		f.SortBy = v.Get("sortBy")
		switch v.Get("direction") {
		case "desc":
			f.Direction = "desc"
		default:
			f.Direction = "asc"
		}
	}
	return f
}
func Create(r *web.Request) *web.Response {
	d := base(r)
	d.Form = PostDTO{}
	cats, e := models.QueryCategory().Get(r)
	if e != nil {
		return web.Fail(e)
	}
	d.Categories = cats
	return web.View("posts.create", d)
}
func Show(r *web.Request) *web.Response {
	p, e := models.QueryPost().With("category").FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	d := base(r)
	x := dto(p)
	x.ContentHTML = template.HTML(uploads.SanitizeContent(p.Content))
	d.Post = &x
	return web.View("posts.show", d)
}
func Edit(r *web.Request) *web.Response {
	p, e := models.QueryPost().FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	d := base(r)
	x := dto(p)
	d.Post = &x
	d.Form = x
	if p.PublishedAt != nil {
		d.Form.PublishedAt = p.PublishedAt.UTC().Format("2006-01-02T15:04")
	}
	d.Categories, _ = models.QueryCategory().Get(r)
	return web.View("posts.edit", d)
}
func Store(r *web.Request) *web.Response { return save(r, nil) }
func Update(r *web.Request) *web.Response {
	p, e := models.QueryPost().FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	return save(r, &p)
}
func save(r *web.Request, p *models.Post) *web.Response {
	input := postInput{}
	if p != nil {
		input.PostID = p.ID
	}
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}
	var localImage *web.Upload
	var remoteImage string
	if r.IsJSON() {
		var body struct {
			Image    string `json:"image"`
			ImageURL string `json:"image_url"`
		}
		if err := r.BindInto(&body); err != nil {
			return web.Fail(err)
		}
		remoteImage = strings.TrimSpace(body.Image)
		if remoteImage == "" {
			remoteImage = strings.TrimSpace(body.ImageURL)
		}
	} else {
		var body struct {
			Image    *web.Upload `json:"image"`
			ImageURL string      `json:"image_url"`
		}
		if err := r.BindInto(&body); err == nil {
			localImage = body.Image
			remoteImage = strings.TrimSpace(body.ImageURL)
		} else {
			// PHP accepts a public URL in the same `image` field as an upload.
			remoteImage = strings.TrimSpace(r.FormValue("image"))
			if remoteImage == "" {
				return web.Fail(err)
			}
		}
	}
	if p == nil && localImage == nil && remoteImage == "" {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "image", Messages: []string{"An image is required."}}}})
	}
	published, err := parsePublishedAt(input.PublishedAt)
	if err != nil {
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: "published_at", Messages: []string{"Enter a valid publication date."}}}})
	}
	image, err := uploads.Prepare(r, localImage, remoteImage)
	if err != nil {
		field := "image"
		if localImage == nil {
			field = "image_url"
		}
		return web.Fail(&web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{"Choose a valid image no larger than 5 MB."}}}})
	}
	var imageKey *string
	if image != nil {
		key, err := image.Store(r)
		if err != nil {
			return web.Fail(err)
		}
		imageKey = &key
	}
	isNew := p == nil
	if isNew {
		p = &models.Post{}
	}
	oldImage := p.Image
	p.Title, p.Slug = input.Title, input.Slug
	p.Description, p.Content = input.Description, uploads.SanitizeContent(input.Content)
	p.CategoryID, p.IsFeatured, p.PublishedAt = input.CategoryID, input.IsFeatured, published
	if len(input.Tags) == 0 {
		p.Tags = nil
	} else {
		tags := db.NewJSON(input.Tags)
		p.Tags = &tags
	}
	if imageKey != nil {
		p.Image = imageKey
	}
	var saveErr error
	if isNew {
		saveErr = model.Create(r, p)
	} else {
		saveErr = model.Save(r, p)
	}
	if saveErr != nil {
		if imageKey != nil {
			_ = uploads.Delete(context.WithoutCancel(r), *imageKey)
		}
		return web.Fail(saveErr)
	}
	if imageKey != nil && oldImage != nil {
		_ = uploads.Delete(context.WithoutCancel(r), *oldImage)
	}
	if r.ExpectsJSON() {
		if isNew {
			return web.Created(map[string]any{"data": apiPost(*p)})
		}
		return web.JSON(map[string]any{"data": apiPost(*p)})
	}
	message := "Post created successfully"
	if !isNew {
		message = "Post updated successfully"
	}
	return web.Redirect("/posts"+queryPart(r)).With("success", locales.Labels(lang(r))[message])
}

func parsePublishedAt(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02T15:04", timeLayoutISO8601} {
		if value, err := time.Parse(layout, value); err == nil {
			value = value.UTC()
			return &value, nil
		}
	}
	return nil, fmt.Errorf("invalid publication date")
}
func Destroy(r *web.Request) *web.Response {
	p, e := models.QueryPost().FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	if e = model.Delete(r, &p); e != nil {
		return web.Fail(e)
	}
	if r.IsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/posts"+queryPart(r)).With("success", locales.Labels(lang(r))["Post deleted successfully"])
}
func Feature(r *web.Request) *web.Response {
	id := r.PathValue("post")
	post, err := models.QueryPost().WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	in := struct {
		ReturnTo string `json:"return_to"`
	}{}
	if err := r.BindInto(&in); err != nil {
		return web.Fail(err)
	}
	to := safeReturnPath(in.ReturnTo, "/posts"+queryPart(r))
	_, e := models.QueryPost().WhereEq("id", id).Update(r, db.Values{"is_featured": db.Raw("NOT is_featured")})
	if e != nil {
		return web.Fail(e)
	}
	message := "Post unfeatured successfully"
	if !post.IsFeatured {
		message = "Post featured successfully"
	}
	return web.Redirect(to).With("success", locales.Labels(lang(r))[message])
}

func safeReturnPath(value, fallback string) string {
	if value == "" || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.ContainsAny(value, "\\\r\n") {
		return fallback
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return fallback
	}
	return value
}
func SwitchLocale(r *web.Request) *web.Response {
	l := r.PathValue("locale")
	switch l {
	case "en", "fr", "ar", "hi", "gu":
	default:
		return web.Abort(http.StatusNotFound)
	}
	to := safeReturnPath(r.URL.Query().Get("return_to"), "/posts")
	c := &http.Cookie{Name: "locale", Value: l, Path: "/", MaxAge: 60 * 60 * 24 * 365, SameSite: http.SameSiteLaxMode}
	return web.Redirect(to).WithCookie(c)
}
func DigestToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
func TokenUser(r *web.Request) (*models.User, error) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, auth.ErrUnauthenticated
	}
	u, e := model.Query[models.User]().WhereEq("api_token", DigestToken(parts[1])).First(r)
	if e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			return nil, auth.ErrUnauthenticated
		}
		return nil, e
	}
	return &u, nil
}
func apiList(r *web.Request) (*pagination.Paginator[models.Post], error) {
	f := parseFilters(r.URL.Query())
	q := models.QueryPost()
	if f.Search != "" {
		q = q.Where("title", "like", "%"+strings.ReplaceAll(f.Search, "%", "\\%")+"%")
	}
	if f.Published {
		q = q.Where("published_at", "<=", time.Now().UTC())
	}
	if f.Direction == "desc" {
		q = q.OrderByDesc(f.SortBy)
	} else {
		q = q.OrderBy(f.SortBy)
	}
	q = q.OrderByDesc("id")
	p, e := q.Paginate(r, r.Page(10))
	if e != nil {
		return nil, e
	}
	return p.WithQueryString(), nil
}
func APIIndex(r *web.Request) *web.Response {
	p, e := apiList(r)
	if e != nil {
		return web.Fail(e)
	}
	items := make([]map[string]any, 0, len(p.Items()))
	for _, post := range p.Items() {
		items = append(items, apiPost(post))
	}
	var from, to any
	if p.Total() > 0 {
		from = (p.CurrentPage()-1)*p.PerPage() + 1
		to = min(p.CurrentPage()*p.PerPage(), p.Total())
	}
	pageLinks := make([]map[string]any, 0, len(p.Links()))
	for _, link := range p.Links() {
		var pageURL, pageNumber any
		if link.URL != "" {
			pageURL = link.URL
		}
		if link.Page > 0 {
			pageNumber = link.Page
		}
		pageLinks = append(pageLinks, map[string]any{"url": pageURL, "label": link.Label, "page": pageNumber, "active": link.Active})
	}
	previous, next := p.PreviousPageURL(), p.NextPageURL()
	var previousLink, nextLink any
	if previous != "" {
		previousLink = previous
	}
	if next != "" {
		nextLink = next
	}
	return web.JSON(map[string]any{
		"data":  items,
		"links": map[string]any{"first": p.URL(1), "last": p.URL(p.LastPage()), "prev": previousLink, "next": nextLink},
		"meta":  map[string]any{"current_page": p.CurrentPage(), "from": from, "last_page": p.LastPage(), "links": pageLinks, "path": r.Root() + r.URL.Path, "per_page": p.PerPage(), "to": to, "total": p.Total()},
	})
}
func APIShow(r *web.Request) *web.Response {
	p, e := models.QueryPost().FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	return web.JSON(map[string]any{"data": apiPost(p)})
}
func APIStore(r *web.Request) *web.Response { return save(r, nil) }
func APIUpdate(r *web.Request) *web.Response {
	p, e := models.QueryPost().FromRoute(r, "post")
	if e != nil {
		return web.Fail(e)
	}
	return save(r, &p)
}
func APIDestroy(r *web.Request) *web.Response {
	p, err := models.QueryPost().FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func apiPost(p models.Post) map[string]any {
	var image any
	if p.Image != nil {
		image = uploads.PublicURL(*p.Image)
	}
	var tags any
	if p.Tags != nil {
		tags = p.Tags.V
	}
	var publishedAt any
	if p.PublishedAt != nil {
		publishedAt = p.PublishedAt
	}
	return map[string]any{
		"id": p.ID, "title": p.Title, "slug": p.Slug, "description": p.Description, "image": image,
		"content": uploads.SanitizeContent(p.Content), "category_id": p.CategoryID, "tags": tags,
		"is_featured": boolInt(p.IsFeatured), "published_at": publishedAt,
		"created_at": p.CreatedAt, "updated_at": p.UpdatedAt, "deleted_at": p.DeletedAt,
	}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
