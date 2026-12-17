package piloterr

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type recorded struct {
	request *http.Request
	body    []byte
}

func newTestClient(t *testing.T, respond func(*http.Request) *http.Response) (*Client, *[]recorded) {
	t.Helper()
	var calls []recorded
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body []byte
		if r.Body != nil {
			body, _ = io.ReadAll(r.Body)
		}
		calls = append(calls, recorded{request: r, body: body})
		return respond(r), nil
	})
	client, err := NewClient("test-key", &ClientOptions{HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	return client, &calls
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func okJSON(*http.Request) *http.Response { return jsonResponse(200, `{"ok":true}`) }

func TestNewClientRequiresAPIKey(t *testing.T) {
	t.Setenv(APIKeyEnvironmentVariable, "")
	var configurationError *ConfigurationError
	if _, err := NewClient("", nil); !errors.As(err, &configurationError) {
		t.Fatalf("expected ConfigurationError, got %v", err)
	}
	if _, err := NewClient("   ", nil); !errors.As(err, &configurationError) {
		t.Fatalf("expected ConfigurationError, got %v", err)
	}
	if _, err := NewClient("k", &ClientOptions{BaseURL: "ftp://x"}); !errors.As(err, &configurationError) {
		t.Fatalf("expected ConfigurationError for BaseURL, got %v", err)
	}
}

func TestNewClientReadsEnvironment(t *testing.T) {
	t.Setenv(APIKeyEnvironmentVariable, "env-key")
	client, err := NewClient("", nil)
	if err != nil || client.apiKey != "env-key" {
		t.Fatalf("unexpected client %v %v", client, err)
	}
}

func TestFeaturedOperation(t *testing.T) {
	client, calls := newTestClient(t, func(*http.Request) *http.Response {
		return jsonResponse(200, `{"hello":"world"}`)
	})
	ctx := context.Background()
	response, err := client.AmazonProduct(ctx, &AmazonProductParams{Query: "B09DFCB66S"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := response.Map()
	if err != nil || data["hello"] != "world" {
		t.Fatalf("unexpected data %v %v", data, err)
	}
	request := (*calls)[0].request
	if request.Method != "GET" || request.URL.Scheme+"://"+request.URL.Host+request.URL.Path != "https://api.piloterr.com/v2/amazon/product" {
		t.Fatalf("unexpected request %s %s", request.Method, request.URL)
	}
	if request.Header.Get("x-api-key") != "test-key" || !strings.HasPrefix(request.Header.Get("User-Agent"), "piloterr-go/") {
		t.Fatalf("unexpected headers %v", request.Header)
	}
}

func TestQuerySerialization(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	_, err := client.Request(context.Background(), "GET", "/v1/anything", map[string]any{
		"text": "a b&c", "flag": false, "count": 0, "ratio": 1.5, "whole": 2.0, "list": []string{"x", "y"}, "nothing": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := (*calls)[0].request.URL.RawQuery
	want := "count=0&flag=false&list=x&list=y&ratio=1.5&text=a%20b%26c&whole=2"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}
}

func TestPostSendsJSONBody(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	_, err := client.Request(context.Background(), "POST", "/v1/anything", map[string]any{"query": "x", "page": 2, "gone": nil})
	if err != nil {
		t.Fatal(err)
	}
	call := (*calls)[0]
	var body map[string]any
	if err := json.Unmarshal(call.body, &body); err != nil {
		t.Fatal(err)
	}
	if call.request.Method != "POST" || call.request.Header.Get("Content-Type") != "application/json" || body["query"] != "x" || body["page"] != 2.0 || len(body) != 2 {
		t.Fatalf("unexpected POST %s %v", call.request.Method, body)
	}
}

func TestPostKeepsGlobalParametersInQuery(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	_, err := client.Request(context.Background(), "POST", "/v1/anything", map[string]any{"query": "x", "is_async": true, "fields": "a"})
	if err != nil {
		t.Fatal(err)
	}
	call := (*calls)[0]
	var body map[string]any
	if err := json.Unmarshal(call.body, &body); err != nil {
		t.Fatal(err)
	}
	query := call.request.URL.Query()
	if len(body) != 1 || body["query"] != "x" || query.Get("is_async") != "true" || query.Get("fields") != "a" {
		t.Fatalf("unexpected POST %v ?%s", body, call.request.URL.RawQuery)
	}
}

func TestPathParameters(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	if _, err := client.Request(context.Background(), "GET", "/v1/items/{id}", map[string]any{"id": "a/b c", "other": 1}); err != nil {
		t.Fatal(err)
	}
	if got := (*calls)[0].request.URL.RawPath; got != "/v1/items/a%2Fb%20c" {
		t.Fatalf("path = %q", got)
	}
	var serializationError *SerializationError
	if _, err := client.Request(context.Background(), "GET", "/v1/items/{id}", nil); !errors.As(err, &serializationError) {
		t.Fatalf("expected SerializationError, got %v", err)
	}
}

func TestRequiredParameters(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	ctx := context.Background()
	_, err := client.AmazonProduct(ctx, &AmazonProductParams{})
	var serializationError *SerializationError
	if !errors.As(err, &serializationError) || len(*calls) != 0 {
		t.Fatalf("expected SerializationError before sending, got %v", err)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	client, _ := newTestClient(t, okJSON)
	ctx := context.Background()
	_, err := client.FinderChewyProducts(ctx, &FinderChewyProductsParams{}, WithMethod("POST"))
	var configurationError *ConfigurationError
	if !errors.As(err, &configurationError) {
		t.Fatalf("expected ConfigurationError, got %v", err)
	}
}

func TestEveryEndpoint(t *testing.T) {
	client, calls := newTestClient(t, func(*http.Request) *http.Response { return jsonResponse(200, `{}`) })
	ctx := context.Background()
	checks := []struct {
		name string
		call func() (*Response, error)
	}{
		{"abcnetau_article", func() (*Response, error) {
			return client.AbcnetauArticle(ctx, &AbcnetauArticleParams{Query: "https://www.abc.net.au/news/2026-12-06/nsw-we-are-one-hanukkah-event-honour-bondi-terror-attack-victims/107467442"})
		}},
		{"abcnetau_search", func() (*Response, error) { return client.AbcnetauSearch(ctx, &AbcnetauSearchParams{}) }},
		{"aboutyou_product", func() (*Response, error) { return client.AboutyouProduct(ctx, &AboutyouProductParams{Query: "test"}) }},
		{"aboutyou_search", func() (*Response, error) {
			return client.AboutyouSearch(ctx, &AboutyouSearchParams{Query: "suede bloom"})
		}},
		{"action_product", func() (*Response, error) { return client.ActionProduct(ctx, &ActionProductParams{Query: "3216159"}) }},
		{"action_search", func() (*Response, error) { return client.ActionSearch(ctx, &ActionSearchParams{Query: "meuble"}) }},
		{"actuenvironnement_article", func() (*Response, error) {
			return client.ActuenvironnementArticle(ctx, &ActuenvironnementArticleParams{Query: "https://www.actu-environnement.com/dossier-actu/dossier-actu-scenario-energie-RTE-ademe-Negawatt-137"})
		}},
		{"actuenvironnement_search", func() (*Response, error) {
			return client.ActuenvironnementSearch(ctx, &ActuenvironnementSearchParams{})
		}},
		{"adidas_product", func() (*Response, error) { return client.AdidasProduct(ctx, &AdidasProductParams{Query: "test"}) }},
		{"adidas_search", func() (*Response, error) { return client.AdidasSearch(ctx, &AdidasSearchParams{Query: "test"}) }},
		{"aeromotors_product", func() (*Response, error) {
			return client.AeromotorsProduct(ctx, &AeromotorsProductParams{Query: "https://aeromotors.fi/tuote/2990402/80303-fae"})
		}},
		{"aeromotors_search", func() (*Response, error) {
			return client.AeromotorsSearch(ctx, &AeromotorsSearchParams{Query: "bosch"})
		}},
		{"aida_search", func() (*Response, error) { return client.AidaSearch(ctx, &AidaSearchParams{}) }},
		{"aldi_product", func() (*Response, error) {
			return client.AldiProduct(ctx, &AldiProductParams{Query: "fiches-produits/filets-danchois-marines-6806.html"})
		}},
		{"aldi_search", func() (*Response, error) {
			return client.AldiSearch(ctx, &AldiSearchParams{Query: "produits/viande-poisson/poisson-crustace.html"})
		}},
		{"alibaba_product", func() (*Response, error) {
			return client.AlibabaProduct(ctx, &AlibabaProductParams{Query: "https://www.alibaba.com/product-detail/Custom-Neon-Light-Acrylic-Neon-Sign_1601175379813.html"})
		}},
		{"alibaba_search", func() (*Response, error) { return client.AlibabaSearch(ctx, &AlibabaSearchParams{Query: "neon"}) }},
		{"aliexpress_product", func() (*Response, error) {
			return client.AliexpressProduct(ctx, &AliexpressProductParams{Query: "https://www.aliexpress.com/item/1005009517624640.html"})
		}},
		{"aliexpress_product_reviews", func() (*Response, error) {
			return client.AliexpressProductReviews(ctx, &AliexpressProductReviewsParams{Query: "1005001388303149"})
		}},
		{"aliexpress_search", func() (*Response, error) { return client.AliexpressSearch(ctx, &AliexpressSearchParams{Query: "meta"}) }},
		{"aliexpress_store_product", func() (*Response, error) {
			return client.AliexpressStoreProduct(ctx, &AliexpressStoreProductParams{Query: "https://www.aliexpress.com/store/1101705614"})
		}},
		{"aljazeera_article", func() (*Response, error) {
			return client.AljazeeraArticle(ctx, &AljazeeraArticleParams{Query: "https://www.aljazeera.com/news/2026/12/6/israel-kills-fifth-hamas-chief-highlighting-gazas-ceasefire-trap-zone"})
		}},
		{"aljazeera_search", func() (*Response, error) { return client.AljazeeraSearch(ctx, &AljazeeraSearchParams{}) }},
		{"allegro_product", func() (*Response, error) {
			return client.AllegroProduct(ctx, &AllegroProductParams{Query: "https://allegro.pl/produkt/slug-uuid?offerId=123"})
		}},
		{"allegro_search", func() (*Response, error) { return client.AllegroSearch(ctx, &AllegroSearchParams{Query: "mufowa"}) }},
		{"almonitor_article", func() (*Response, error) {
			return client.AlmonitorArticle(ctx, &AlmonitorArticleParams{Query: "https://www.al-monitor.com/originals/2026/12/lebanons-aoun-warns-against-escalation-after-pro-hezbollah-protests"})
		}},
		{"almonitor_search", func() (*Response, error) { return client.AlmonitorSearch(ctx, &AlmonitorSearchParams{}) }},
		{"amazon_product", func() (*Response, error) { return client.AmazonProduct(ctx, &AmazonProductParams{Query: "B09DFCB66S"}) }},
		{"amazon_product_offer", func() (*Response, error) {
			return client.AmazonProductOffer(ctx, &AmazonProductOfferParams{Query: "B093C9B1HK"})
		}},
		{"amazon_search", func() (*Response, error) {
			return client.AmazonSearch(ctx, &AmazonSearchParams{Query: "playstation 5"})
		}},
		{"apartments_property", func() (*Response, error) {
			return client.ApartmentsProperty(ctx, &ApartmentsPropertyParams{Query: "https://www.apartments.com/141-e-33rd-st-new-york-ny-unit-si-fl16-id43/p6b4mes/"})
		}},
		{"apartments_search", func() (*Response, error) {
			return client.ApartmentsSearch(ctx, &ApartmentsSearchParams{Query: "https://www.apartments.com/new-york-ny/3"})
		}},
		{"apotea_product", func() (*Response, error) {
			return client.ApoteaProduct(ctx, &ApoteaProductParams{Query: "https://www.apotea.se/alvedon-filmdragerad-tablett-500-mg-20-st"})
		}},
		{"apotea_search", func() (*Response, error) { return client.ApoteaSearch(ctx, &ApoteaSearchParams{Query: "alvedon"}) }},
		{"argenprop_property", func() (*Response, error) {
			return client.ArgenpropProperty(ctx, &ArgenpropPropertyParams{Query: "https://www.argenprop.com/departamento-en-venta-en-palermo-chico-5-ambientes--20724993"})
		}},
		{"argenprop_search", func() (*Response, error) {
			return client.ArgenpropSearch(ctx, &ArgenpropSearchParams{Query: "palermo"})
		}},
		{"argos_product", func() (*Response, error) { return client.ArgosProduct(ctx, &ArgosProductParams{Query: "test"}) }},
		{"argos_search", func() (*Response, error) { return client.ArgosSearch(ctx, &ArgosSearchParams{Query: "laptop"}) }},
		{"arstechnica_article", func() (*Response, error) {
			return client.ArstechnicaArticle(ctx, &ArstechnicaArticleParams{Query: "https://arstechnica.com/gaming/2026/12/steams-canceled-next-fest-leaves-indie-developers-scrambling-to-survive/"})
		}},
		{"arstechnica_search", func() (*Response, error) { return client.ArstechnicaSearch(ctx, &ArstechnicaSearchParams{}) }},
		{"arxiv_paper", func() (*Response, error) {
			return client.ArxivPaper(ctx, &ArxivPaperParams{Query: "2201.00978 or https://arxiv.org/abs/cond-mat/0011267v1."})
		}},
		{"arxiv_search", func() (*Response, error) {
			return client.ArxivSearch(ctx, &ArxivSearchParams{Query: "electron. A paper URL such as https://arxiv.org/abs/2201.00978 returns 400."})
		}},
		{"asahi_article", func() (*Response, error) {
			return client.AsahiArticle(ctx, &AsahiArticleParams{Query: "https://www.asahi.com/articles/ASVD64FKXVD6UTFL00PM.html"})
		}},
		{"asahi_search", func() (*Response, error) { return client.AsahiSearch(ctx, &AsahiSearchParams{}) }},
		{"asos_product", func() (*Response, error) { return client.AsosProduct(ctx, &AsosProductParams{Query: "test"}) }},
		{"asos_search", func() (*Response, error) { return client.AsosSearch(ctx, &AsosSearchParams{Query: "test"}) }},
		{"auchan_product", func() (*Response, error) {
			return client.AuchanProduct(ctx, &AuchanProductParams{Query: "https://www.auchan.fr/charles-alice-specialite-pommes-mangues-sans-sucres-ajoutes/pr-C1177497"})
		}},
		{"auchan_search", func() (*Response, error) { return client.AuchanSearch(ctx, &AuchanSearchParams{Query: "pomme"}) }},
		{"autoblog_article", func() (*Response, error) {
			return client.AutoblogArticle(ctx, &AutoblogArticleParams{Query: "https://www.autoblog.com/news/nissans-private-car-collection-is-a-time-capsule-of-its-american-history"})
		}},
		{"autoblog_search", func() (*Response, error) { return client.AutoblogSearch(ctx, &AutoblogSearchParams{}) }},
		{"autodoc_product", func() (*Response, error) {
			return client.AutodocProduct(ctx, &AutodocProductParams{Query: "https://www.auto-doc.fr/ridex/7999541"})
		}},
		{"autodoc_product_related", func() (*Response, error) {
			return client.AutodocProductRelated(ctx, &AutodocProductRelatedParams{Query: "https://www.auto-doc.fr/ridex/7999541", MakerID: 93, VehicleType: "test", MakerName: "RENAULT", ProductID: 7999541})
		}},
		{"autodoc_search", func() (*Response, error) {
			return client.AutodocSearch(ctx, &AutodocSearchParams{Query: "https://www.auto-doc.fr/search?keyword=frein"})
		}},
		{"autoeurope_result", func() (*Response, error) {
			return client.AutoeuropeResult(ctx, &AutoeuropeResultParams{OfferID: "3CD30DE2D9BE4CE8FC28E20D2702FCC7", Pickup: "CDG", PickupDate: "2026-11-06", DropoffDate: "2026-11-09"})
		}},
		{"autoeurope_search", func() (*Response, error) {
			return client.AutoeuropeSearch(ctx, &AutoeuropeSearchParams{Pickup: "CDG", PickupDate: "2026-11-06", DropoffDate: "2026-11-09"})
		}},
		{"autoscout24_ad", func() (*Response, error) {
			return client.Autoscout24Ad(ctx, &Autoscout24AdParams{Query: "https://www.autoscout24.fr/offres/porsche-macan-s-diesel-pano-1-hand-diesel-or-cat_ma57mo20311-547632b2-e4fc-47f3-8143-1a2d7b276366"})
		}},
		{"autoscout24_search", func() (*Response, error) {
			return client.Autoscout24Search(ctx, &Autoscout24SearchParams{Query: "https://www.autoscout24.fr/lst/volkswagen/golf?atype=C"})
		}},
		{"autotrader_ad", func() (*Response, error) {
			return client.AutotraderAd(ctx, &AutotraderAdParams{Query: "https://www.autotrader.co.uk/car-details/202606053030491"})
		}},
		{"autotrader_search", func() (*Response, error) {
			return client.AutotraderSearch(ctx, &AutotraderSearchParams{Query: "https://www.autotrader.co.uk/car-search?channel=cars&postcode=W1F%208EB&price_search_type=total&sort=relevance&page=1"})
		}},
		{"bbc_article", func() (*Response, error) {
			return client.BbcArticle(ctx, &BbcArticleParams{Query: "https://www.bbc.com/news/articles/cmkgk17zkgqeo"})
		}},
		{"bbc_search", func() (*Response, error) { return client.BbcSearch(ctx, &BbcSearchParams{}) }},
		{"bellingcat_article", func() (*Response, error) {
			return client.BellingcatArticle(ctx, &BellingcatArticleParams{Query: "https://www.bellingcat.com/news/2026/12/05/beyond-nitazenes-a-new-generation-of-deadly-synthetic-opioids-emerges/"})
		}},
		{"bellingcat_search", func() (*Response, error) { return client.BellingcatSearch(ctx, &BellingcatSearchParams{}) }},
		{"benzinga_article", func() (*Response, error) {
			return client.BenzingaArticle(ctx, &BenzingaArticleParams{Query: "https://www.benzinga.com"})
		}},
		{"benzinga_search", func() (*Response, error) { return client.BenzingaSearch(ctx, &BenzingaSearchParams{}) }},
		{"bestbuy_product", func() (*Response, error) {
			return client.BestbuyProduct(ctx, &BestbuyProductParams{Query: "https://www.bestbuy.com/product/gigabyte-aero-x16-copilot-pc-165hz-wqxga-rtx-5070-ryzen-ai-7-350-1tb-ssd-16gb-ddr5-windows-11-lunar-white/J3GWPQC2RQ"})
		}},
		{"bestbuy_product_reviews", func() (*Response, error) {
			return client.BestbuyProductReviews(ctx, &BestbuyProductReviewsParams{Query: "test"})
		}},
		{"bestbuy_search", func() (*Response, error) { return client.BestbuySearch(ctx, &BestbuySearchParams{Query: "machine"}) }},
		{"betalist_search", func() (*Response, error) { return client.BetalistSearch(ctx, &BetalistSearchParams{Query: "ai"}) }},
		{"betalist_startup", func() (*Response, error) {
			return client.BetalistStartup(ctx, &BetalistStartupParams{Query: "batchdata"})
		}},
		{"bfmtv_article", func() (*Response, error) {
			return client.BfmtvArticle(ctx, &BfmtvArticleParams{Query: "https://www.bfmtv.com/economie/economie-social/david-lisnard-voudrait-il-privatiser-la-secu-il-faut-fouiller-dans-son-site-de-campagne-pour-decouvrir-ce-qu-il-veut-faire-s-inspirer-du-modele-neerlandais_AV-202612040106.html"})
		}},
		{"bfmtv_search", func() (*Response, error) { return client.BfmtvSearch(ctx, &BfmtvSearchParams{}) }},
		{"bhphotovideo_product", func() (*Response, error) {
			return client.BhphotovideoProduct(ctx, &BhphotovideoProductParams{Query: "1948568-REG"})
		}},
		{"bhphotovideo_search", func() (*Response, error) {
			return client.BhphotovideoSearch(ctx, &BhphotovideoSearchParams{Query: "sandisk extreme pro"})
		}},
		{"bigmat_product", func() (*Response, error) { return client.BigmatProduct(ctx, &BigmatProductParams{Query: "test"}) }},
		{"bigmat_search", func() (*Response, error) { return client.BigmatSearch(ctx, &BigmatSearchParams{Query: "ciment"}) }},
		{"bild_article", func() (*Response, error) {
			return client.BildArticle(ctx, &BildArticleParams{Query: "https://www.bild.de/ratgeber/gesundheit/kinder/bild-kindergesundheitsgipfel-83891608.bild.html"})
		}},
		{"bild_search", func() (*Response, error) { return client.BildSearch(ctx, &BildSearchParams{}) }},
		{"billboard_article", func() (*Response, error) {
			return client.BillboardArticle(ctx, &BillboardArticleParams{Query: "https://www.billboard.com/music/chart-beat/grand-theft-auto-iv-album-second-week-atop-billboard-200-1236396437/"})
		}},
		{"billboard_search", func() (*Response, error) { return client.BillboardSearch(ctx, &BillboardSearchParams{}) }},
		{"bing_search", func() (*Response, error) {
			return client.BingSearch(ctx, &BingSearchParams{Query: "artificial intelligence news 2024"})
		}},
		{"biopharmadive_article", func() (*Response, error) {
			return client.BiopharmadiveArticle(ctx, &BiopharmadiveArticleParams{Query: "https://www.biopharmadive.com/news/biotech-charts-fda-leadership-changes-pd1-vegf-stocks/876410/"})
		}},
		{"biopharmadive_search", func() (*Response, error) { return client.BiopharmadiveSearch(ctx, &BiopharmadiveSearchParams{}) }},
		{"bitiba_product", func() (*Response, error) {
			return client.BitibaProduct(ctx, &BitibaProductParams{Query: "75036. A search link returns 400."})
		}},
		{"bitiba_search", func() (*Response, error) { return client.BitibaSearch(ctx, &BitibaSearchParams{Query: "test"}) }},
		{"bland_ad", func() (*Response, error) {
			return client.BlandAd(ctx, &BlandAdParams{Query: "https://www.bland.is/til-solu/raftaeki/simar-og-fylgihlutir/iphone-17/5307471/"})
		}},
		{"bland_search", func() (*Response, error) { return client.BlandSearch(ctx, &BlandSearchParams{Query: "iphone"}) }},
		{"bleacherreport_article", func() (*Response, error) {
			return client.BleacherreportArticle(ctx, &BleacherreportArticleParams{Query: "https://bleacherreport.com/articles/25541172-2026-nfl-week-13-biggest-takeaways-every-team"})
		}},
		{"bleacherreport_search", func() (*Response, error) { return client.BleacherreportSearch(ctx, &BleacherreportSearchParams{}) }},
		{"bleepingcomputer_article", func() (*Response, error) {
			return client.BleepingcomputerArticle(ctx, &BleepingcomputerArticleParams{Query: "https://www.bleepingcomputer.com/news/security/fbi-urges-automated-defenses-against-ai-powered-cyberattacks/"})
		}},
		{"bleepingcomputer_search", func() (*Response, error) { return client.BleepingcomputerSearch(ctx, &BleepingcomputerSearchParams{}) }},
		{"blocket_ad", func() (*Response, error) {
			return client.BlocketAd(ctx, &BlocketAdParams{Query: "https://www.blocket.se/recommerce/forsale/item/28139555"})
		}},
		{"blocket_search", func() (*Response, error) { return client.BlocketSearch(ctx, &BlocketSearchParams{Query: "cykel"}) }},
		{"bol_product", func() (*Response, error) { return client.BolProduct(ctx, &BolProductParams{Query: "9300000240171676"}) }},
		{"bol_search", func() (*Response, error) { return client.BolSearch(ctx, &BolSearchParams{Query: "lego"}) }},
		{"booking_attraction_info", func() (*Response, error) {
			return client.BookingAttractionInfo(ctx, &BookingAttractionInfoParams{Query: "https://www.booking.com/attractions/fr/pre4ksvwxdrd-seine-river-sightseeing-cruise.fr.html"})
		}},
		{"booking_attraction_search", func() (*Response, error) {
			return client.BookingAttractionSearch(ctx, &BookingAttractionSearchParams{Query: "https://www.booking.com/attractions/searchresults/fr/paris.fr.html"})
		}},
		{"booking_car_search", func() (*Response, error) {
			return client.BookingCarSearch(ctx, &BookingCarSearchParams{Query: "Paris"})
		}},
		{"booking_destination_countries", func() (*Response, error) {
			return client.BookingDestinationCountries(ctx, &BookingDestinationCountriesParams{})
		}},
		{"booking_destination_info", func() (*Response, error) {
			return client.BookingDestinationInfo(ctx, &BookingDestinationInfoParams{Query: "https://www.booking.com/city/fr/paris.fr.html"})
		}},
		{"booking_flight_search", func() (*Response, error) {
			return client.BookingFlightSearch(ctx, &BookingFlightSearchParams{Query: "PAR-LON"})
		}},
		{"booking_hotel_info", func() (*Response, error) {
			return client.BookingHotelInfo(ctx, &BookingHotelInfoParams{Query: "https://www.booking.com/hotel/fr/elysee-montmartre.fr.html"})
		}},
		{"booking_hotel_reviews", func() (*Response, error) {
			return client.BookingHotelReviews(ctx, &BookingHotelReviewsParams{Query: "https://www.booking.com/hotel/fr/elysee-montmartre.fr.html"})
		}},
		{"booking_hotel_search", func() (*Response, error) {
			return client.BookingHotelSearch(ctx, &BookingHotelSearchParams{Query: "Paris"})
		}},
		{"booking_location_search", func() (*Response, error) {
			return client.BookingLocationSearch(ctx, &BookingLocationSearchParams{Query: "Paris"})
		}},
		{"boulanger_product", func() (*Response, error) {
			return client.BoulangerProduct(ctx, &BoulangerProductParams{Query: "https://www.boulanger.com/ref/1193303"})
		}},
		{"boulanger_search", func() (*Response, error) {
			return client.BoulangerSearch(ctx, &BoulangerSearchParams{Query: "aspirateur"})
		}},
		{"boursier_article", func() (*Response, error) {
			return client.BoursierArticle(ctx, &BoursierArticleParams{Query: "https://www.boursier.com/actions/actualites/news/nvidia-reporte-son-depot-10-q-des-comptes-trimestriels-est-ce-gravissime-999673.html"})
		}},
		{"boursier_search", func() (*Response, error) { return client.BoursierSearch(ctx, &BoursierSearchParams{}) }},
		{"boursorama_article", func() (*Response, error) {
			return client.BoursoramaArticle(ctx, &BoursoramaArticleParams{Query: "https://www.boursorama.com/actualite-economique/actualites/budget-le-senat-s-oppose-frontalement-au-gouvernement-sur-le-photovoltaique-84751d19109d7aec7830ef34820cff8f"})
		}},
		{"boursorama_search", func() (*Response, error) { return client.BoursoramaSearch(ctx, &BoursoramaSearchParams{}) }},
		{"brave_search", func() (*Response, error) {
			return client.BraveSearch(ctx, &BraveSearchParams{Query: "best programming languages 2024"})
		}},
		{"breakingdefense_article", func() (*Response, error) {
			return client.BreakingdefenseArticle(ctx, &BreakingdefenseArticleParams{Query: "https://breakingdefense.com/2026/12/lockheed-eyes-european-partners-for-low-cost-ground-launched-jassm-cruise-missile-exec/"})
		}},
		{"breakingdefense_search", func() (*Response, error) { return client.BreakingdefenseSearch(ctx, &BreakingdefenseSearchParams{}) }},
		{"bricklink_product", func() (*Response, error) { return client.BricklinkProduct(ctx, &BricklinkProductParams{Query: "test"}) }},
		{"bricklink_search", func() (*Response, error) { return client.BricklinkSearch(ctx, &BricklinkSearchParams{Query: "test"}) }},
		{"brickwatch_search", func() (*Response, error) { return client.BrickwatchSearch(ctx, &BrickwatchSearchParams{Query: "test"}) }},
		{"brickwatch_set", func() (*Response, error) { return client.BrickwatchSet(ctx, &BrickwatchSetParams{Query: "test"}) }},
		{"bricodepot_product", func() (*Response, error) {
			return client.BricodepotProduct(ctx, &BricodepotProductParams{Query: "https://www.bricodepot.fr/p/3373270014082/compresseur-coaxial-50l-vertical-10-bars-accessoires-1"})
		}},
		{"bricodepot_search", func() (*Response, error) {
			return client.BricodepotSearch(ctx, &BricodepotSearchParams{Query: "https://www.bricodepot.fr/produits/outillage/outillage-electroportatif-a-main-et-accessoire/perceuse-visseuse-et-outillage-de-percage/perceuse-visseuse-et-perceuse-a-percussion-sans-fil"})
		}},
		{"bricorama_product", func() (*Response, error) {
			return client.BricoramaProduct(ctx, &BricoramaProductParams{Query: "https://www.bricorama.fr/p/perceuse-visseuse-sans-fil-18v/3999991691267"})
		}},
		{"bricorama_search", func() (*Response, error) {
			return client.BricoramaSearch(ctx, &BricoramaSearchParams{Query: "perceuse"})
		}},
		{"businessinsider_article", func() (*Response, error) {
			return client.BusinessinsiderArticle(ctx, &BusinessinsiderArticleParams{Query: "https://www.businessinsider.com/career-coaches-millennials-job-market-anxiety-quitting-2026-12"})
		}},
		{"businessinsider_search", func() (*Response, error) { return client.BusinessinsiderSearch(ctx, &BusinessinsiderSearchParams{}) }},
		{"canarymedia_article", func() (*Response, error) {
			return client.CanarymediaArticle(ctx, &CanarymediaArticleParams{Query: "https://www.canarymedia.com/articles/solar/2026-year-of-lost-solar-north-carolina"})
		}},
		{"canarymedia_search", func() (*Response, error) { return client.CanarymediaSearch(ctx, &CanarymediaSearchParams{}) }},
		{"capital_article", func() (*Response, error) {
			return client.CapitalArticle(ctx, &CapitalArticleParams{Query: "https://www.capital.fr/votre-retraite/pension-revalorisee-en-2027-les-pensions-des-retraites-seront-indexees-assure-jean-philippe-tanguy-1532452"})
		}},
		{"capital_search", func() (*Response, error) { return client.CapitalSearch(ctx, &CapitalSearchParams{}) }},
		{"capterra_reviews", func() (*Response, error) { return client.CapterraReviews(ctx, &CapterraReviewsParams{Query: "test"}) }},
		{"capterra_search", func() (*Response, error) {
			return client.CapterraSearch(ctx, &CapterraSearchParams{Query: "project-management-software"})
		}},
		{"carnival_search", func() (*Response, error) { return client.CarnivalSearch(ctx, &CarnivalSearchParams{}) }},
		{"carrefour_product", func() (*Response, error) {
			return client.CarrefourProduct(ctx, &CarrefourProductParams{Query: "https://www.carrefour.fr/p/oeufs-de-caille-le-gaulois-3266980075934"})
		}},
		{"carrefour_search", func() (*Response, error) { return client.CarrefourSearch(ctx, &CarrefourSearchParams{Query: "pomme"}) }},
		{"carrefour_suggest", func() (*Response, error) { return client.CarrefourSuggest(ctx, &CarrefourSuggestParams{Query: "coca"}) }},
		{"castorama_product", func() (*Response, error) {
			return client.CastoramaProduct(ctx, &CastoramaProductParams{Query: "https://www.castorama.fr/mastic-bain-et-cuisine-rubson-blanc-280ml/5410091628840_CAFR.prd"})
		}},
		{"castorama_search", func() (*Response, error) {
			return client.CastoramaSearch(ctx, &CastoramaSearchParams{Query: "joint-silicone"})
		}},
		{"cbsnews_article", func() (*Response, error) {
			return client.CbsnewsArticle(ctx, &CbsnewsArticleParams{Query: "https://www.cbsnews.com/news/chuck-schumer-retiring-2028-senate-democrats/"})
		}},
		{"cbsnews_search", func() (*Response, error) { return client.CbsnewsSearch(ctx, &CbsnewsSearchParams{}) }},
		{"cbssports_article", func() (*Response, error) {
			return client.CbssportsArticle(ctx, &CbssportsArticleParams{Query: "https://www.cbssports.com/betting/news/college-football/"})
		}},
		{"cbssports_search", func() (*Response, error) { return client.CbssportsSearch(ctx, &CbssportsSearchParams{}) }},
		{"cdiscount_product", func() (*Response, error) {
			return client.CdiscountProduct(ctx, &CdiscountProductParams{Query: "https://www.cdiscount.com/dp.aspx?sku=geb3283981070560"})
		}},
		{"cdiscount_product_offer", func() (*Response, error) {
			return client.CdiscountProductOffer(ctx, &CdiscountProductOfferParams{Query: "https://www.cdiscount.com/mp-352880-auc3283981039048.html"})
		}},
		{"cdiscount_search", func() (*Response, error) {
			return client.CdiscountSearch(ctx, &CdiscountSearchParams{Query: "https://www.cdiscount.com/search/10/laptop.html"})
		}},
		{"celebritycruises_search", func() (*Response, error) {
			return client.CelebritycruisesSearch(ctx, &CelebritycruisesSearchParams{Query: "https://www.celebritycruises.com/cruises"})
		}},
		{"centris_property", func() (*Response, error) {
			return client.CentrisProperty(ctx, &CentrisPropertyParams{Query: "https://www.centris.ca/en/condos~for-sale~montreal-le-sud-ouest/17796540"})
		}},
		{"centris_search", func() (*Response, error) { return client.CentrisSearch(ctx, &CentrisSearchParams{Query: "montreal"}) }},
		{"cfnewsimmo_article", func() (*Response, error) {
			return client.CfnewsimmoArticle(ctx, &CfnewsimmoArticleParams{Query: "https://www.cfnewsimmo.net/L-actualite/Transactions/Panattoni-deploie-ses-capitaux-en-Alsace-509791"})
		}},
		{"cfnewsimmo_search", func() (*Response, error) { return client.CfnewsimmoSearch(ctx, &CfnewsimmoSearchParams{}) }},
		{"cfodive_article", func() (*Response, error) {
			return client.CfodiveArticle(ctx, &CfodiveArticleParams{Query: "https://www.cfodive.com/news/us-employers-unexpectedly-shed-6000-jobs-last-month-hiring-slowed/876496/"})
		}},
		{"cfodive_search", func() (*Response, error) { return client.CfodiveSearch(ctx, &CfodiveSearchParams{}) }},
		{"challenges_article", func() (*Response, error) {
			return client.ChallengesArticle(ctx, &ChallengesArticleParams{Query: "https://www.challenges.fr/economie/exclusif-les-grands-patrons-parlent-moins-mais-on-parle-toujours-deux-decouvrez-le-classement-challenges-des-patrons-les-plus-influents-de-france_647160"})
		}},
		{"challenges_search", func() (*Response, error) { return client.ChallengesSearch(ctx, &ChallengesSearchParams{}) }},
		{"chewy_product", func() (*Response, error) { return client.ChewyProduct(ctx, &ChewyProductParams{Query: "test"}) }},
		{"chewy_search", func() (*Response, error) { return client.ChewySearch(ctx, &ChewySearchParams{Query: "test"}) }},
		{"chrono24_product", func() (*Response, error) { return client.Chrono24Product(ctx, &Chrono24ProductParams{Query: "test"}) }},
		{"chrono24_search", func() (*Response, error) { return client.Chrono24Search(ctx, &Chrono24SearchParams{}) }},
		{"clarin_article", func() (*Response, error) {
			return client.ClarinArticle(ctx, &ClarinArticleParams{Query: "https://www.clarin.com/deportes/f1-gp-abu-dhabi-colapinto-vivo-hora-carrera-grilla-largada-ver-formula-1_0_If5ryCEiN4.html"})
		}},
		{"clarin_search", func() (*Response, error) { return client.ClarinSearch(ctx, &ClarinSearchParams{}) }},
		{"clearedjobs_job", func() (*Response, error) {
			return client.ClearedjobsJob(ctx, &ClearedjobsJobParams{Query: "analyst-washington-district-of-columbia-1902823."})
		}},
		{"clearedjobs_search", func() (*Response, error) {
			return client.ClearedjobsSearch(ctx, &ClearedjobsSearchParams{Query: "analyst. A job URL returns 400."})
		}},
		{"climatehome_article", func() (*Response, error) {
			return client.ClimatehomeArticle(ctx, &ClimatehomeArticleParams{Query: "https://www.climatechangenews.com/2026/12/04/ipcc-agrees-2027-budget-but-leaves-key-meetings-hostage-to-report-timeline-row/"})
		}},
		{"climatehome_search", func() (*Response, error) { return client.ClimatehomeSearch(ctx, &ClimatehomeSearchParams{}) }},
		{"cna_article", func() (*Response, error) {
			return client.CnaArticle(ctx, &CnaArticleParams{Query: "https://www.channelnewsasia.com/singapore/jetstar-airways-budget-airlines-singapore-travellers-6607741"})
		}},
		{"cna_search", func() (*Response, error) { return client.CnaSearch(ctx, &CnaSearchParams{}) }},
		{"cnbc_article", func() (*Response, error) {
			return client.CnbcArticle(ctx, &CnbcArticleParams{Query: "https://www.cnbc.com/2026/12/03/stock-market-today-live-updates.html"})
		}},
		{"cnbc_search", func() (*Response, error) { return client.CnbcSearch(ctx, &CnbcSearchParams{}) }},
		{"cnn_article", func() (*Response, error) {
			return client.CnnArticle(ctx, &CnnArticleParams{Query: "https://www.cnn.com/2026/12/06/politics/live-news/chuck-schumer-senate-democrats"})
		}},
		{"cnn_search", func() (*Response, error) { return client.CnnSearch(ctx, &CnnSearchParams{}) }},
		{"cointelegraph_article", func() (*Response, error) {
			return client.CointelegraphArticle(ctx, &CointelegraphArticleParams{Query: "https://cointelegraph.com/news/nsa-mulls-restrictions-on-ai-powered-cryptography-research-reuters"})
		}},
		{"cointelegraph_search", func() (*Response, error) { return client.CointelegraphSearch(ctx, &CointelegraphSearchParams{}) }},
		{"company", func() (*Response, error) { return client.Company(ctx, &CompanyParams{Query: "gucci.com"}) }},
		{"coolblue_product", func() (*Response, error) {
			return client.CoolblueProduct(ctx, &CoolblueProductParams{Query: "https://www.coolblue.be/nl/product/905648/sony-wh-1000xm5-zwart.html"})
		}},
		{"coolblue_search", func() (*Response, error) {
			return client.CoolblueSearch(ctx, &CoolblueSearchParams{Query: "sony wh-1000xm5"})
		}},
		{"coolshop_product", func() (*Response, error) {
			return client.CoolshopProduct(ctx, &CoolshopProductParams{Query: "https://www.coolshop.is/vara/lego-lego-iconic-festive-gingerbread-house-40809/23T87K/"})
		}},
		{"coolshop_search", func() (*Response, error) { return client.CoolshopSearch(ctx, &CoolshopSearchParams{Query: "lego"}) }},
		{"copart_lot", func() (*Response, error) { return client.CopartLot(ctx, &CopartLotParams{Query: "55295666"}) }},
		{"copart_search", func() (*Response, error) { return client.CopartSearch(ctx, &CopartSearchParams{Query: "chevrolet"}) }},
		{"corriere_article", func() (*Response, error) {
			return client.CorriereArticle(ctx, &CorriereArticleParams{Query: "https://www.corriere.it/elezioni/2027/politiche/sondaggi/26_novembre_28/sondaggio-pagnoncelli-fdi-scende-eb69044b-e303-4b71-a414-05cd0f36exlk.shtml"})
		}},
		{"corriere_search", func() (*Response, error) { return client.CorriereSearch(ctx, &CorriereSearchParams{}) }},
		{"costacrociere_search", func() (*Response, error) { return client.CostacrociereSearch(ctx, &CostacrociereSearchParams{}) }},
		{"costco_product", func() (*Response, error) { return client.CostcoProduct(ctx, &CostcoProductParams{Query: "4000266385"}) }},
		{"costco_search", func() (*Response, error) { return client.CostcoSearch(ctx, &CostcoSearchParams{Query: "home"}) }},
		{"courthousenews_article", func() (*Response, error) {
			return client.CourthousenewsArticle(ctx, &CourthousenewsArticleParams{Query: "https://www.courthousenews.com/supreme-court-wont-block-firing-squad-execution-of-fort-hood-shooter/"})
		}},
		{"courthousenews_search", func() (*Response, error) { return client.CourthousenewsSearch(ctx, &CourthousenewsSearchParams{}) }},
		{"craigslist_ad", func() (*Response, error) {
			return client.CraigslistAd(ctx, &CraigslistAdParams{Query: "https://www.craigslist.org/view/d/brooklyn-columbia-mens-rapid-rivers/4PqnjGuq6faA85haaiLjDt"})
		}},
		{"craigslist_search", func() (*Response, error) {
			return client.CraigslistSearch(ctx, &CraigslistSearchParams{Query: "bicycle"})
		}},
		{"crunchbase_company_info", func() (*Response, error) { return client.CrunchbaseCompanyInfo(ctx, &CrunchbaseCompanyInfoParams{}) }},
		{"crunchbase_event", func() (*Response, error) {
			return client.CrunchbaseEvent(ctx, &CrunchbaseEventParams{Query: "london-tech-week-2025"})
		}},
		{"crunchbase_funding_round", func() (*Response, error) {
			return client.CrunchbaseFundingRound(ctx, &CrunchbaseFundingRoundParams{Query: "openai-secondary-market--3bab6e98"})
		}},
		{"crunchbase_funding_rounds", func() (*Response, error) {
			return client.CrunchbaseFundingRounds(ctx, &CrunchbaseFundingRoundsParams{})
		}},
		{"crunchbase_people_info", func() (*Response, error) {
			return client.CrunchbasePeopleInfo(ctx, &CrunchbasePeopleInfoParams{Query: "alex-martin"})
		}},
		{"crunchbase_search", func() (*Response, error) {
			return client.CrunchbaseSearch(ctx, &CrunchbaseSearchParams{Query: "openai"})
		}},
		{"cultura_product", func() (*Response, error) {
			return client.CulturaProduct(ctx, &CulturaProductParams{Query: "https://www.cultura.com/p-harry-potter-et-le-prisonnier-d-azkaban-illustre-par-minalima-9782075193993.html"})
		}},
		{"cultura_search", func() (*Response, error) {
			return client.CulturaSearch(ctx, &CulturaSearchParams{Query: "harry potter"})
		}},
		{"cyberscoop_article", func() (*Response, error) {
			return client.CyberscoopArticle(ctx, &CyberscoopArticleParams{Query: "https://cyberscoop.com/anthropic-openai-cryptography-weaknesses-post-quantum-migration/"})
		}},
		{"cyberscoop_search", func() (*Response, error) { return client.CyberscoopSearch(ctx, &CyberscoopSearchParams{}) }},
		{"cybersecuritydive_article", func() (*Response, error) {
			return client.CybersecuritydiveArticle(ctx, &CybersecuritydiveArticleParams{Query: "https://www.cybersecuritydive.com/news/doordash-november-cyberattack-automated-ai-tools/876429/"})
		}},
		{"cybersecuritydive_search", func() (*Response, error) {
			return client.CybersecuritydiveSearch(ctx, &CybersecuritydiveSearchParams{})
		}},
		{"daft_property", func() (*Response, error) { return client.DaftProperty(ctx, &DaftPropertyParams{Query: "test"}) }},
		{"daft_search", func() (*Response, error) { return client.DaftSearch(ctx, &DaftSearchParams{Query: "dublin"}) }},
		{"dailydev_post", func() (*Response, error) {
			return client.DailydevPost(ctx, &DailydevPostParams{Query: "https://daily.dev/posts/it-s-not-just-you-next-js-is-getting-harder-to-use-g9eaukjmn"})
		}},
		{"dailydev_search", func() (*Response, error) { return client.DailydevSearch(ctx, &DailydevSearchParams{Query: "react"}) }},
		{"dailymaverick_article", func() (*Response, error) {
			return client.DailymaverickArticle(ctx, &DailymaverickArticleParams{Query: "https://www.dailymaverick.co.za/article/2026-12-05-geordin-hill-lewis-holds-the-key-to-south-africas-data-centre-future/"})
		}},
		{"dailymaverick_search", func() (*Response, error) { return client.DailymaverickSearch(ctx, &DailymaverickSearchParams{}) }},
		{"darkreading_article", func() (*Response, error) {
			return client.DarkreadingArticle(ctx, &DarkreadingArticleParams{Query: "https://www.darkreading.com/cyber-risk/security-skeptic-guide-frontier-model-speculation"})
		}},
		{"darkreading_search", func() (*Response, error) { return client.DarkreadingSearch(ctx, &DarkreadingSearchParams{}) }},
		{"darty_product", func() (*Response, error) {
			return client.DartyProduct(ctx, &DartyProductParams{Query: "https://www.darty.com/nav/achat/petit_electromenager/aspirateur-balai_main/aspirateur_balai/dyson_piston_animal.html"})
		}},
		{"darty_search", func() (*Response, error) { return client.DartySearch(ctx, &DartySearchParams{Query: "aspirateur"}) }},
		{"datasets_linkedin_company", func() (*Response, error) {
			return client.DatasetsLinkedinCompany(ctx, &DatasetsLinkedinCompanyParams{})
		}},
		{"dba_ad", func() (*Response, error) {
			return client.DbaAd(ctx, &DbaAdParams{Query: "https://www.dba.dk/recommerce/forsale/item/26892479"})
		}},
		{"dba_search", func() (*Response, error) { return client.DbaSearch(ctx, &DbaSearchParams{Query: "cykel"}) }},
		{"deadline_article", func() (*Response, error) {
			return client.DeadlineArticle(ctx, &DeadlineArticleParams{Query: "https://deadline.com/2026/12/box-office-violent-night-2-hunger-games-1237240635/"})
		}},
		{"deadline_search", func() (*Response, error) { return client.DeadlineSearch(ctx, &DeadlineSearchParams{}) }},
		{"dealseek_deal", func() (*Response, error) {
			return client.DealseekDeal(ctx, &DealseekDealParams{Query: "https://dealseek.com/dp/B0GWFGPMQ4"})
		}},
		{"dealseek_search", func() (*Response, error) { return client.DealseekSearch(ctx, &DealseekSearchParams{Query: "laptop"}) }},
		{"decathlon_product", func() (*Response, error) {
			return client.DecathlonProduct(ctx, &DecathlonProductParams{Query: "https://www.decathlon.fr/p/gourde-alu-1l-avec-bouchon-instantane-composee-a-100percent-dalu-recycle-bleu/330041/c98m8612536"})
		}},
		{"decathlon_search", func() (*Response, error) { return client.DecathlonSearch(ctx, &DecathlonSearchParams{Query: "gourde"}) }},
		{"decrypt_article", func() (*Response, error) {
			return client.DecryptArticle(ctx, &DecryptArticleParams{Query: "https://decrypt.co/news/artificial-intelligence"})
		}},
		{"decrypt_search", func() (*Response, error) { return client.DecryptSearch(ctx, &DecryptSearchParams{}) }},
		{"defensenews_article", func() (*Response, error) {
			return client.DefensenewsArticle(ctx, &DefensenewsArticleParams{Query: "https://www.defensenews.com/news/pentagon-congress/2026/11/30/majority-of-listings-in-tricare-provider-directories-are-inaccurate-watchdog-finds/"})
		}},
		{"defensenews_search", func() (*Response, error) { return client.DefensenewsSearch(ctx, &DefensenewsSearchParams{}) }},
		{"democracynow_article", func() (*Response, error) {
			return client.DemocracynowArticle(ctx, &DemocracynowArticleParams{Query: "https://www.democracynow.org/2026/12/4/nvidia_huang"})
		}},
		{"democracynow_search", func() (*Response, error) { return client.DemocracynowSearch(ctx, &DemocracynowSearchParams{}) }},
		{"depop_product", func() (*Response, error) { return client.DepopProduct(ctx, &DepopProductParams{Query: "test"}) }},
		{"depop_search", func() (*Response, error) { return client.DepopSearch(ctx, &DepopSearchParams{Query: "test"}) }},
		{"despegar_ad", func() (*Response, error) { return client.DespegarAd(ctx, &DespegarAdParams{Query: "test"}) }},
		{"despegar_flight_search", func() (*Response, error) {
			return client.DespegarFlightSearch(ctx, &DespegarFlightSearchParams{Query: "BUE-MAD"})
		}},
		{"despegar_hotel_rooms", func() (*Response, error) {
			return client.DespegarHotelRooms(ctx, &DespegarHotelRoomsParams{Query: "https://www.despegar.com.ar/accommodations/detail/1612020/2026-12-15/2026-12-16/2"})
		}},
		{"despegar_location_search", func() (*Response, error) {
			return client.DespegarLocationSearch(ctx, &DespegarLocationSearchParams{Query: "Buenos Aires"})
		}},
		{"despegar_search", func() (*Response, error) {
			return client.DespegarSearch(ctx, &DespegarSearchParams{Query: "Buenos Aires"})
		}},
		{"devhunt_product", func() (*Response, error) {
			return client.DevhuntProduct(ctx, &DevhuntProductParams{Query: "spring-prompt"})
		}},
		{"devhunt_search", func() (*Response, error) {
			return client.DevhuntSearch(ctx, &DevhuntSearchParams{Query: "https://devhunt.org/tools/ai"})
		}},
		{"digikey_product", func() (*Response, error) {
			return client.DigikeyProduct(ctx, &DigikeyProductParams{Query: "https://www.digikey.fr/fr/products/detail/phoenix-contact/2981965/3604293"})
		}},
		{"digikey_search", func() (*Response, error) {
			return client.DigikeySearch(ctx, &DigikeySearchParams{Query: "phoenix contact"})
		}},
		{"dior_product", func() (*Response, error) { return client.DiorProduct(ctx, &DiorProductParams{Query: "test"}) }},
		{"doaj_article", func() (*Response, error) {
			return client.DoajArticle(ctx, &DoajArticleParams{Query: "000004687a3a411cb466625281f2ceb0."})
		}},
		{"doaj_journal", func() (*Response, error) { return client.DoajJournal(ctx, &DoajJournalParams{Query: "2747-173X."}) }},
		{"doaj_search", func() (*Response, error) {
			return client.DoajSearch(ctx, &DoajSearchParams{Query: "climate. An article or journal URL returns 400."})
		}},
		{"domain_dnsbl", func() (*Response, error) { return client.DomainDnsbl(ctx, &DomainDnsblParams{Query: "185.122.10.10"}) }},
		{"domain_malicious", func() (*Response, error) {
			return client.DomainMalicious(ctx, &DomainMaliciousParams{Query: "197.33.189.70"})
		}},
		{"domain_whois", func() (*Response, error) { return client.DomainWhois(ctx, &DomainWhoisParams{Query: "piloterr.com"}) }},
		{"domaincomau_property", func() (*Response, error) {
			return client.DomaincomauProperty(ctx, &DomaincomauPropertyParams{Query: "https://www.domain.com.au/7d-27-31-ocean-street-n-bondi-nsw-2026-2021178032"})
		}},
		{"domaincomau_search", func() (*Response, error) {
			return client.DomaincomauSearch(ctx, &DomaincomauSearchParams{Query: "Bondi NSW 2026"})
		}},
		{"donedeal_ad", func() (*Response, error) {
			return client.DonedealAd(ctx, &DonedealAdParams{Query: "https://www.donedeal.ie/phones-for-sale/iphone-15-pink/43495555"})
		}},
		{"donedeal_search", func() (*Response, error) { return client.DonedealSearch(ctx, &DonedealSearchParams{Query: "iphone"}) }},
		{"duckduckgo_search", func() (*Response, error) { return client.DuckduckgoSearch(ctx, &DuckduckgoSearchParams{Query: "test"}) }},
		{"e360_article", func() (*Response, error) {
			return client.E360Article(ctx, &E360ArticleParams{Query: "https://e360.yale.edu/features/2026-midterm-elections-states-environment"})
		}},
		{"e360_search", func() (*Response, error) { return client.E360Search(ctx, &E360SearchParams{}) }},
		{"ebay_product", func() (*Response, error) { return client.EbayProduct(ctx, &EbayProductParams{Query: "257758922911"}) }},
		{"ebay_search", func() (*Response, error) { return client.EbaySearch(ctx, &EbaySearchParams{Query: "laptop"}) }},
		{"elcorteingles_product", func() (*Response, error) {
			return client.ElcorteinglesProduct(ctx, &ElcorteinglesProductParams{Query: "A200910175"})
		}},
		{"elcorteingles_search", func() (*Response, error) {
			return client.ElcorteinglesSearch(ctx, &ElcorteinglesSearchParams{Query: "marino"})
		}},
		{"eleclerc_product", func() (*Response, error) {
			return client.EleclercProduct(ctx, &EleclercProductParams{Query: "3564700201442"})
		}},
		{"eleclerc_search", func() (*Response, error) { return client.EleclercSearch(ctx, &EleclercSearchParams{Query: "pomme"}) }},
		{"eleclerc_suggest", func() (*Response, error) { return client.EleclercSuggest(ctx, &EleclercSuggestParams{Query: "pomme"}) }},
		{"electrek_article", func() (*Response, error) {
			return client.ElectrekArticle(ctx, &ElectrekArticleParams{Query: "https://electrek.co/2026/12/04/tesla-china-partial-approval-assisted-driving-vs-fsd/"})
		}},
		{"electrek_search", func() (*Response, error) { return client.ElectrekSearch(ctx, &ElectrekSearchParams{}) }},
		{"elkjop_product", func() (*Response, error) {
			return client.ElkjopProduct(ctx, &ElkjopProductParams{Query: "https://www.elgiganten.dk/product/mobil-tablet-smartwatch/mobiltelefon/samsung-galaxy-a57-5g-smartphone-8128gb-marinebla/1059805"})
		}},
		{"elkjop_search", func() (*Response, error) {
			return client.ElkjopSearch(ctx, &ElkjopSearchParams{Query: "hovedtelefoner"})
		}},
		{"elko_product", func() (*Response, error) {
			return client.ElkoProduct(ctx, &ElkoProductParams{Query: "https://elko.is/vorur/apple-airpods-pro-3-406385/MFHP4ZMA"})
		}},
		{"elko_search", func() (*Response, error) { return client.ElkoSearch(ctx, &ElkoSearchParams{Query: "iphone"}) }},
		{"elmundo_article", func() (*Response, error) {
			return client.ElmundoArticle(ctx, &ElmundoArticleParams{Query: "https://www.elmundo.es/espana/2026/12/06/6b1562b5fc6c8323778b4577.html"})
		}},
		{"elmundo_search", func() (*Response, error) { return client.ElmundoSearch(ctx, &ElmundoSearchParams{}) }},
		{"elpais_article", func() (*Response, error) {
			return client.ElpaisArticle(ctx, &ElpaisArticleParams{Query: "https://elpais.com/espana/2026-12-06/feijoo-una-coalicion-bien-acordada-da-estabilidad-a-la-nacion.html"})
		}},
		{"elpais_search", func() (*Response, error) { return client.ElpaisSearch(ctx, &ElpaisSearchParams{}) }},
		{"email_analyzes", func() (*Response, error) { return client.EmailAnalyzes(ctx, &EmailAnalyzesParams{Query: "airbus.com"}) }},
		{"email_finder", func() (*Response, error) { return client.EmailFinder(ctx, &EmailFinderParams{Query: "Jane Doe"}) }},
		{"email_verify", func() (*Response, error) {
			return client.EmailVerify(ctx, &EmailVerifyParams{Query: "jane.doe@example.com"})
		}},
		{"endclothing_product", func() (*Response, error) {
			return client.EndclothingProduct(ctx, &EndclothingProductParams{Query: "test"})
		}},
		{"endclothing_search", func() (*Response, error) {
			return client.EndclothingSearch(ctx, &EndclothingSearchParams{Query: "test"})
		}},
		{"endpoints_article", func() (*Response, error) {
			return client.EndpointsArticle(ctx, &EndpointsArticleParams{Query: "https://endpoints.news/topic-hub/ai-drug-discovery-news-analysis-and-interviews/"})
		}},
		{"endpoints_search", func() (*Response, error) { return client.EndpointsSearch(ctx, &EndpointsSearchParams{}) }},
		{"epicgames_product", func() (*Response, error) { return client.EpicgamesProduct(ctx, &EpicgamesProductParams{Query: "test"}) }},
		{"epicgames_search", func() (*Response, error) { return client.EpicgamesSearch(ctx, &EpicgamesSearchParams{Query: "test"}) }},
		{"etsy_listing", func() (*Response, error) {
			return client.EtsyListing(ctx, &EtsyListingParams{Query: "https://www.etsy.com/listing/4325622429/handmade-ceramic-mug-natural-white"})
		}},
		{"etsy_search", func() (*Response, error) { return client.EtsySearch(ctx, &EtsySearchParams{Query: "ceramic mug"}) }},
		{"eurogamer_article", func() (*Response, error) {
			return client.EurogamerArticle(ctx, &EurogamerArticleParams{Query: "https://www.eurogamer.net/upcoming-video-games-2026-releases"})
		}},
		{"eurogamer_search", func() (*Response, error) { return client.EurogamerSearch(ctx, &EurogamerSearchParams{}) }},
		{"euronews_article", func() (*Response, error) {
			return client.EuronewsArticle(ctx, &EuronewsArticleParams{Query: "https://www.euronews.com/2026/12/06/poland-intercepts-russian-il-20-reconnaissance-plane-over-baltic-sea"})
		}},
		{"euronews_search", func() (*Response, error) { return client.EuronewsSearch(ctx, &EuronewsSearchParams{}) }},
		{"europages_company", func() (*Response, error) {
			return client.EuropagesCompany(ctx, &EuropagesCompanyParams{Query: "https://www.europages.fr/fr/company/synyco-sas-22106635"})
		}},
		{"europages_search", func() (*Response, error) {
			return client.EuropagesSearch(ctx, &EuropagesSearchParams{Query: "emballage"})
		}},
		{"eventbrite_event", func() (*Response, error) {
			return client.EventbriteEvent(ctx, &EventbriteEventParams{Query: "2002625586037"})
		}},
		{"eventbrite_search", func() (*Response, error) { return client.EventbriteSearch(ctx, &EventbriteSearchParams{}) }},
		{"expedia_ad", func() (*Response, error) {
			return client.ExpediaAd(ctx, &ExpediaAdParams{Query: "https://www.expedia.com/New-York-Hotels-Hilton-New-York-Fashion-District.h3117215.Hotel-Information"})
		}},
		{"expedia_flight", func() (*Response, error) { return client.ExpediaFlight(ctx, &ExpediaFlightParams{Query: "JFK-LAX"}) }},
		{"expedia_search", func() (*Response, error) {
			return client.ExpediaSearch(ctx, &ExpediaSearchParams{Query: "https://euro.expedia.net/Hotel-Search?currency=EUR&siteid=4400&destination=Toulouse"})
		}},
		{"fashionphile_product", func() (*Response, error) {
			return client.FashionphileProduct(ctx, &FashionphileProductParams{Query: "celine-supple-shiny-lambskin-little-new-luggage-black-1978804"})
		}},
		{"fashionphile_search", func() (*Response, error) {
			return client.FashionphileSearch(ctx, &FashionphileSearchParams{Query: "celine"})
		}},
		{"fastcompany_article", func() (*Response, error) {
			return client.FastcompanyArticle(ctx, &FastcompanyArticleParams{Query: "https://www.fastcompany.com"})
		}},
		{"fastcompany_search", func() (*Response, error) { return client.FastcompanySearch(ctx, &FastcompanySearchParams{}) }},
		{"faz_article", func() (*Response, error) {
			return client.FazArticle(ctx, &FazArticleParams{Query: "https://www.faz.net/aktuell/wirtschaft/mehr-wirtschaft/merz-klingbeil-und-die-reform-jetzt-kommt-die-rente-mit-70-accg-201735130.html"})
		}},
		{"faz_search", func() (*Response, error) { return client.FazSearch(ctx, &FazSearchParams{}) }},
		{"fazier_product", func() (*Response, error) {
			return client.FazierProduct(ctx, &FazierProductParams{Query: "spumio-clean"})
		}},
		{"fazier_search", func() (*Response, error) { return client.FazierSearch(ctx, &FazierSearchParams{Query: "daily"}) }},
		{"feedback", func() (*Response, error) { return client.Feedback(ctx, &FeedbackParams{Message: "test"}) }},
		{"fiercepharma_article", func() (*Response, error) {
			return client.FiercepharmaArticle(ctx, &FiercepharmaArticleParams{Query: "https://www.fiercepharma.com"})
		}},
		{"fiercepharma_search", func() (*Response, error) { return client.FiercepharmaSearch(ctx, &FiercepharmaSearchParams{}) }},
		{"finder_chewy_products", func() (*Response, error) { return client.FinderChewyProducts(ctx, &FinderChewyProductsParams{}) }},
		{"finder_eleclerc_stores", func() (*Response, error) {
			return client.FinderEleclercStores(ctx, &FinderEleclercStoresParams{Query: "paris"})
		}},
		{"finder_google_countries", func() (*Response, error) {
			return client.FinderGoogleCountries(ctx, &FinderGoogleCountriesParams{Query: "fr"})
		}},
		{"finder_google_languages", func() (*Response, error) {
			return client.FinderGoogleLanguages(ctx, &FinderGoogleLanguagesParams{Query: "french"})
		}},
		{"finder_google_locations", func() (*Response, error) {
			return client.FinderGoogleLocations(ctx, &FinderGoogleLocationsParams{Query: "Paris"})
		}},
		{"finder_leroymerlin_products", func() (*Response, error) {
			return client.FinderLeroymerlinProducts(ctx, &FinderLeroymerlinProductsParams{})
		}},
		{"finder_leroymerlin_stores", func() (*Response, error) {
			return client.FinderLeroymerlinStores(ctx, &FinderLeroymerlinStoresParams{Query: "balma"})
		}},
		{"finder_linkedin_industries", func() (*Response, error) {
			return client.FinderLinkedinIndustries(ctx, &FinderLinkedinIndustriesParams{Query: "software development"})
		}},
		{"finder_mrbricolage_stores", func() (*Response, error) {
			return client.FinderMrbricolageStores(ctx, &FinderMrbricolageStoresParams{Query: "matignon"})
		}},
		{"finn_ad", func() (*Response, error) {
			return client.FinnAd(ctx, &FinnAdParams{Query: "https://www.finn.no/recommerce/forsale/item/417198901"})
		}},
		{"finn_search", func() (*Response, error) { return client.FinnSearch(ctx, &FinnSearchParams{Query: "sykkel"}) }},
		{"fiverr_profile_info", func() (*Response, error) {
			return client.FiverrProfileInfo(ctx, &FiverrProfileInfoParams{Query: "https://www.fiverr.com/username"})
		}},
		{"fiverr_search", func() (*Response, error) {
			return client.FiverrSearch(ctx, &FiverrSearchParams{Query: "https://www.fiverr.com/search/gigs?query=website+development"})
		}},
		{"flipkart_product", func() (*Response, error) {
			return client.FlipkartProduct(ctx, &FlipkartProductParams{Query: "https://www.flipkart.com/apple-iphone-15-black-128-gb/p/itm6ac6485515ae4"})
		}},
		{"flipkart_search", func() (*Response, error) { return client.FlipkartSearch(ctx, &FlipkartSearchParams{Query: "laptop"}) }},
		{"fnac_product", func() (*Response, error) { return client.FnacProduct(ctx, &FnacProductParams{Query: "23428278"}) }},
		{"fnac_search", func() (*Response, error) { return client.FnacSearch(ctx, &FnacSearchParams{Query: "iphone"}) }},
		{"folha_article", func() (*Response, error) {
			return client.FolhaArticle(ctx, &FolhaArticleParams{Query: "https://www1.folha.uol.com.br/blogs/o-mundo-e-uma-bola/2026/12/gremio-e-mirassol-manipulam-resultado-e-ficara-por-isso-mesmo.shtml"})
		}},
		{"folha_search", func() (*Response, error) { return client.FolhaSearch(ctx, &FolhaSearchParams{}) }},
		{"forbes_article", func() (*Response, error) {
			return client.ForbesArticle(ctx, &ForbesArticleParams{Query: "https://www.forbes.com"})
		}},
		{"forbes_search", func() (*Response, error) { return client.ForbesSearch(ctx, &ForbesSearchParams{}) }},
		{"foreignpolicy_article", func() (*Response, error) {
			return client.ForeignpolicyArticle(ctx, &ForeignpolicyArticleParams{Query: "https://foreignpolicy.com/2026/11/30/spain-election-right-wing-vox-abascal-feijoo/"})
		}},
		{"foreignpolicy_search", func() (*Response, error) { return client.ForeignpolicySearch(ctx, &ForeignpolicySearchParams{}) }},
		{"forever21_product", func() (*Response, error) { return client.Forever21Product(ctx, &Forever21ProductParams{Query: "test"}) }},
		{"fortune_article", func() (*Response, error) {
			return client.FortuneArticle(ctx, &FortuneArticleParams{Query: "https://fortune.com/2026/12/06/stock-market-today-23-5-trading-nvidia-jensen-huang-intelligence-hearing-fed-rate-hike-fomc-meeting/"})
		}},
		{"fortune_search", func() (*Response, error) { return client.FortuneSearch(ctx, &FortuneSearchParams{}) }},
		{"fotocasa_ad", func() (*Response, error) {
			return client.FotocasaAd(ctx, &FotocasaAdParams{Query: "https://www.fotocasa.es/es/comprar/vivienda/madrid-capital/aire-acondicionado-calefaccion-terraza-ascensor-amueblado/190589697/d"})
		}},
		{"fotocasa_search", func() (*Response, error) { return client.FotocasaSearch(ctx, &FotocasaSearchParams{Query: "madrid"}) }},
		{"foxnews_article", func() (*Response, error) {
			return client.FoxnewsArticle(ctx, &FoxnewsArticleParams{Query: "https://www.foxnews.com/us/survivors-witnesses-recount-nidal-hasans-firing-squad-execution-17-years-after-fort-hood-attack"})
		}},
		{"foxnews_search", func() (*Response, error) { return client.FoxnewsSearch(ctx, &FoxnewsSearchParams{}) }},
		{"france24_article", func() (*Response, error) {
			return client.France24Article(ctx, &France24ArticleParams{Query: "https://www.france24.com/en/live/20261206-middle-east-live-israel-says-it-killed-hamas-military-chief-in-gaza-strike"})
		}},
		{"france24_search", func() (*Response, error) { return client.France24Search(ctx, &France24SearchParams{}) }},
		{"franceinfo_article", func() (*Response, error) {
			return client.FranceinfoArticle(ctx, &FranceinfoArticleParams{Query: "https://www.franceinfo.fr/monde/iran/crise-dans-le-detroit-d-ormuz/"})
		}},
		{"franceinfo_search", func() (*Response, error) { return client.FranceinfoSearch(ctx, &FranceinfoSearchParams{}) }},
		{"franchisedirect_franchise", func() (*Response, error) {
			return client.FranchisedirectFranchise(ctx, &FranchisedirectFranchiseParams{Query: "https://www.franchisedirect.com/coffee-franchises/coffeenow"})
		}},
		{"franchisedirect_search", func() (*Response, error) {
			return client.FranchisedirectSearch(ctx, &FranchisedirectSearchParams{Query: "coffee"})
		}},
		{"freightwaves_article", func() (*Response, error) {
			return client.FreightwavesArticle(ctx, &FreightwavesArticleParams{Query: "https://www.freightwaves.com/news/borderlands-mexico-breaking-the-borders-digital-wall-could-transform-trucking-gateways"})
		}},
		{"freightwaves_search", func() (*Response, error) { return client.FreightwavesSearch(ctx, &FreightwavesSearchParams{}) }},
		{"fressnapf_product", func() (*Response, error) {
			return client.FressnapfProduct(ctx, &FressnapfProductParams{Query: "https://www.fressnapf.de/p/royal-canin-maxi-adult-15-kg-1003112004/"})
		}},
		{"fressnapf_search", func() (*Response, error) {
			return client.FressnapfSearch(ctx, &FressnapfSearchParams{Query: "halsband"})
		}},
		{"fromjapan_auction", func() (*Response, error) {
			return client.FromjapanAuction(ctx, &FromjapanAuctionParams{Query: "https://www.fromjapan.co.jp/japan/fr/auction/yahoo/input/x1255375564/"})
		}},
		{"fromjapan_search", func() (*Response, error) {
			return client.FromjapanSearch(ctx, &FromjapanSearchParams{Query: "https://www.fromjapan.co.jp/japan/fr/item/search/dz/Al_11_Yh_RaRmMr_N_N_0A00ja0000_N/"})
		}},
		{"funda_property", func() (*Response, error) {
			return client.FundaProperty(ctx, &FundaPropertyParams{Query: "https://www.funda.nl/detail/koop/amsterdam/appartement-hillegomstraat-57-1/44654106/"})
		}},
		{"funda_search", func() (*Response, error) { return client.FundaSearch(ctx, &FundaSearchParams{Query: "amsterdam"}) }},
		{"g2_product_info", func() (*Response, error) { return client.G2ProductInfo(ctx, &G2ProductInfoParams{Query: "postman"}) }},
		{"gamekult_article", func() (*Response, error) {
			return client.GamekultArticle(ctx, &GamekultArticleParams{Query: "https://www.gamekult.com/jeux/the-legend-of-zelda-ocarina-of-time-3050889477.html"})
		}},
		{"gamekult_search", func() (*Response, error) { return client.GamekultSearch(ctx, &GamekultSearchParams{}) }},
		{"github_user_info", func() (*Response, error) {
			return client.GithubUserInfo(ctx, &GithubUserInfoParams{Query: "https://github.com/example-user"})
		}},
		{"glassdoor_company_info", func() (*Response, error) {
			return client.GlassdoorCompanyInfo(ctx, &GlassdoorCompanyInfoParams{Query: "1692882"})
		}},
		{"glassdoor_company_search", func() (*Response, error) {
			return client.GlassdoorCompanySearch(ctx, &GlassdoorCompanySearchParams{Query: "airbus"})
		}},
		{"glassdoor_job_info", func() (*Response, error) {
			return client.GlassdoorJobInfo(ctx, &GlassdoorJobInfoParams{Query: "1010283388161"})
		}},
		{"glassdoor_job_search", func() (*Response, error) {
			return client.GlassdoorJobSearch(ctx, &GlassdoorJobSearchParams{Query: "security"})
		}},
		{"globeandmail_article", func() (*Response, error) {
			return client.GlobeandmailArticle(ctx, &GlobeandmailArticleParams{Query: "https://www.theglobeandmail.com/world/article-eight-killed-in-attack-on-canadian-operated-mining-project-in-pakistan/"})
		}},
		{"globeandmail_search", func() (*Response, error) { return client.GlobeandmailSearch(ctx, &GlobeandmailSearchParams{}) }},
		{"globest_article", func() (*Response, error) {
			return client.GlobestArticle(ctx, &GlobestArticleParams{Query: "https://www.globest.com"})
		}},
		{"globest_search", func() (*Response, error) { return client.GlobestSearch(ctx, &GlobestSearchParams{}) }},
		{"goat_prices", func() (*Response, error) { return client.GoatPrices(ctx, &GoatPricesParams{Query: "test"}) }},
		{"goat_product", func() (*Response, error) { return client.GoatProduct(ctx, &GoatProductParams{Query: "test"}) }},
		{"goat_search", func() (*Response, error) { return client.GoatSearch(ctx, &GoatSearchParams{Query: "jordan"}) }},
		{"goat_trends", func() (*Response, error) { return client.GoatTrends(ctx, &GoatTrendsParams{}) }},
		{"goodreads_book", func() (*Response, error) { return client.GoodreadsBook(ctx, &GoodreadsBookParams{Query: "44767458"}) }},
		{"goodreads_search", func() (*Response, error) { return client.GoodreadsSearch(ctx, &GoodreadsSearchParams{Query: "dune"}) }},
		{"google_images", func() (*Response, error) {
			return client.GoogleImages(ctx, &GoogleImagesParams{Query: "mountain landscape"})
		}},
		{"google_jobs", func() (*Response, error) {
			return client.GoogleJobs(ctx, &GoogleJobsParams{Query: "software engineer"})
		}},
		{"google_maps", func() (*Response, error) {
			return client.GoogleMaps(ctx, &GoogleMapsParams{Query: "coffee shop paris"})
		}},
		{"google_news", func() (*Response, error) {
			return client.GoogleNews(ctx, &GoogleNewsParams{Query: "artificial intelligence news"})
		}},
		{"google_search", func() (*Response, error) {
			return client.GoogleSearch(ctx, &GoogleSearchParams{Query: "best electric cars 2024"})
		}},
		{"google_search_ai", func() (*Response, error) {
			return client.GoogleSearchAI(ctx, &GoogleSearchAIParams{Query: "what is mozilla firefox"})
		}},
		{"google_search_autocomplete", func() (*Response, error) {
			return client.GoogleSearchAutocomplete(ctx, &GoogleSearchAutocompleteParams{Query: "coffee"})
		}},
		{"google_shopping", func() (*Response, error) {
			return client.GoogleShopping(ctx, &GoogleShoppingParams{Query: "playstation 5"})
		}},
		{"google_videos", func() (*Response, error) {
			return client.GoogleVideos(ctx, &GoogleVideosParams{Query: "paris travel guide"})
		}},
		{"googleadstransparency_ad", func() (*Response, error) {
			return client.GoogleadstransparencyAd(ctx, &GoogleadstransparencyAdParams{Query: "https://adstransparency.google.com/advertiser/AR10904289436120383489/creative/CR10927354991047868417?region=FR"})
		}},
		{"googleadstransparency_search", func() (*Response, error) {
			return client.GoogleadstransparencySearch(ctx, &GoogleadstransparencySearchParams{Query: "webapi.group"})
		}},
		{"grainger_product", func() (*Response, error) { return client.GraingerProduct(ctx, &GraingerProductParams{Query: "3FRU1"}) }},
		{"grainger_search", func() (*Response, error) { return client.GraingerSearch(ctx, &GraingerSearchParams{Query: "carolina"}) }},
		{"greenhouse_job", func() (*Response, error) {
			return client.GreenhouseJob(ctx, &GreenhouseJobParams{Query: "discord/8806482002 or https://job-boards.greenhouse.io/discord/jobs/8806482002."})
		}},
		{"greenhouse_search", func() (*Response, error) {
			return client.GreenhouseSearch(ctx, &GreenhouseSearchParams{Query: "discord. A job URL returns 400."})
		}},
		{"grist_article", func() (*Response, error) {
			return client.GristArticle(ctx, &GristArticleParams{Query: "https://grist.org/culture/carspreading-suvs-fuel-economy-regulations/"})
		}},
		{"grist_search", func() (*Response, error) { return client.GristSearch(ctx, &GristSearchParams{}) }},
		{"grocerydive_article", func() (*Response, error) {
			return client.GrocerydiveArticle(ctx, &GrocerydiveArticleParams{Query: "https://www.grocerydive.com/news/the-friday-checkout-thanksgiving-foot-traffic-grocery-supermarkets/876347/"})
		}},
		{"grocerydive_search", func() (*Response, error) { return client.GrocerydiveSearch(ctx, &GrocerydiveSearchParams{}) }},
		{"gsaelibrary_contract", func() (*Response, error) {
			return client.GsaelibraryContract(ctx, &GsaelibraryContractParams{Query: "https://www.gsaelibrary.gsa.gov/ElibMain/contractorInfo.do?contractNumber=GS-07F-0239T&contractorName=US+RADAR+INC&executeQuery=YES"})
		}},
		{"gsaelibrary_search", func() (*Response, error) {
			return client.GsaelibrarySearch(ctx, &GsaelibrarySearchParams{Query: "radar"})
		}},
		{"guloggratis_ad", func() (*Response, error) {
			return client.GuloggratisAd(ctx, &GuloggratisAdParams{Query: "https://www.guloggratis.dk/annonce/725ecc01-5d7b-4020-b9fb-c3c0de7126f7/dame-cykel"})
		}},
		{"guloggratis_search", func() (*Response, error) {
			return client.GuloggratisSearch(ctx, &GuloggratisSearchParams{Query: "cykel"})
		}},
		{"gumtree_ad", func() (*Response, error) {
			return client.GumtreeAd(ctx, &GumtreeAdParams{Query: "https://www.gumtree.com/p/other-bikes/2025-giant-ar1-medium-gravel-bike/1805940481"})
		}},
		{"gumtree_search", func() (*Response, error) { return client.GumtreeSearch(ctx, &GumtreeSearchParams{Query: "bicycle"}) }},
		{"haaretz_article", func() (*Response, error) {
			return client.HaaretzArticle(ctx, &HaaretzArticleParams{Query: "https://www.haaretz.com/israel-news/israel-politics/2026-12-06/ty-article/.premium/eisenkot-set-to-announce-government-sunday-eyes-monday-swearing-in/000001a2-4a64-df29-afbb-7fed9a7d0000"})
		}},
		{"haaretz_search", func() (*Response, error) { return client.HaaretzSearch(ctx, &HaaretzSearchParams{}) }},
		{"hackernews_item", func() (*Response, error) { return client.HackernewsItem(ctx, &HackernewsItemParams{Query: "1"}) }},
		{"hackernews_search", func() (*Response, error) {
			return client.HackernewsSearch(ctx, &HackernewsSearchParams{Query: "python"})
		}},
		{"hackernews_user", func() (*Response, error) { return client.HackernewsUser(ctx, &HackernewsUserParams{Query: "pg"}) }},
		{"healthcaredive_article", func() (*Response, error) {
			return client.HealthcarediveArticle(ctx, &HealthcarediveArticleParams{Query: "https://www.healthcaredive.com/news/most-seniors-dont-know-about-medicares-glp-1-pilot/876469/"})
		}},
		{"healthcaredive_search", func() (*Response, error) { return client.HealthcarediveSearch(ctx, &HealthcarediveSearchParams{}) }},
		{"hermes_product", func() (*Response, error) { return client.HermesProduct(ctx, &HermesProductParams{Query: "test"}) }},
		{"hindustantimes_article", func() (*Response, error) {
			return client.HindustantimesArticle(ctx, &HindustantimesArticleParams{Query: "https://tech.hindustantimes.com/ht-verified/home-appliances/xiaomi-mijia-smart-air-purifier-6-review-i-tested-its-performance-during-peak-pollution-days-ht-verified-71796034518886.html"})
		}},
		{"hindustantimes_search", func() (*Response, error) { return client.HindustantimesSearch(ctx, &HindustantimesSearchParams{}) }},
		{"hm_product", func() (*Response, error) { return client.HmProduct(ctx, &HmProductParams{Query: "test"}) }},
		{"hm_search", func() (*Response, error) { return client.HmSearch(ctx, &HmSearchParams{Query: "test"}) }},
		{"hollywoodreporter_article", func() (*Response, error) {
			return client.HollywoodreporterArticle(ctx, &HollywoodreporterArticleParams{Query: "https://www.hollywoodreporter.com/movies/movie-news/2026-la-film-critics-association-awards-winners-1236769190/"})
		}},
		{"hollywoodreporter_search", func() (*Response, error) {
			return client.HollywoodreporterSearch(ctx, &HollywoodreporterSearchParams{})
		}},
		{"homestra_ad", func() (*Response, error) {
			return client.HomestraAd(ctx, &HomestraAdParams{Query: "https://homestra.com/property/charming-4-bedroom-stone-house-with-historic-towers-in-idyllic-french-village/"})
		}},
		{"homestra_search", func() (*Response, error) {
			return client.HomestraSearch(ctx, &HomestraSearchParams{Query: "https://homestra.com/list/houses-for-sale/?maximum-price=900000&minimum-price=75000&page=1"})
		}},
		{"housingwire_article", func() (*Response, error) {
			return client.HousingwireArticle(ctx, &HousingwireArticleParams{Query: "https://www.housingwire.com/articles/2026-mega-brokerages-ma/"})
		}},
		{"housingwire_search", func() (*Response, error) { return client.HousingwireSearch(ctx, &HousingwireSearchParams{}) }},
		{"hrdive_article", func() (*Response, error) {
			return client.HrdiveArticle(ctx, &HrdiveArticleParams{Query: "https://www.hrdive.com/news/employees-are-staying-at-their-jobs-longer-as-hiring-and-quitting-slow/876444/"})
		}},
		{"hrdive_search", func() (*Response, error) { return client.HrdiveSearch(ctx, &HrdiveSearchParams{}) }},
		{"huffpost_article", func() (*Response, error) {
			return client.HuffpostArticle(ctx, &HuffpostArticleParams{Query: "https://www.huffpost.com/entry/2026-tv-shows-movies-trailers_l_695d5381e4b0b1914ed1ce5b/liveblog_6ace7c52e4b0649434791616"})
		}},
		{"huffpost_search", func() (*Response, error) { return client.HuffpostSearch(ctx, &HuffpostSearchParams{}) }},
		{"huggingface_model", func() (*Response, error) {
			return client.HuggingfaceModel(ctx, &HuggingfaceModelParams{Query: "google-bert/bert-base-uncased"})
		}},
		{"huggingface_search", func() (*Response, error) {
			return client.HuggingfaceSearch(ctx, &HuggingfaceSearchParams{Query: "bert"})
		}},
		{"huuto_ad", func() (*Response, error) {
			return client.HuutoAd(ctx, &HuutoAdParams{Query: "https://www.huuto.net/kohteet/kiss-kirja/655226938"})
		}},
		{"huuto_search", func() (*Response, error) { return client.HuutoSearch(ctx, &HuutoSearchParams{Query: "kirja"}) }},
		{"idealista_property", func() (*Response, error) {
			return client.IdealistaProperty(ctx, &IdealistaPropertyParams{Query: "https://www.idealista.com/fr/inmueble/111463799/"})
		}},
		{"idealista_provinces", func() (*Response, error) { return client.IdealistaProvinces(ctx, &IdealistaProvincesParams{}) }},
		{"idealista_search", func() (*Response, error) {
			return client.IdealistaSearch(ctx, &IdealistaSearchParams{Query: "https://www.idealista.com/venta-viviendas/barcelona/ciutat-vella/la-barceloneta/"})
		}},
		{"idealo_product", func() (*Response, error) {
			return client.IdealoProduct(ctx, &IdealoProductParams{Query: "https://www.idealo.es/precios/205227870/asics-novablast-5-1011b974.html"})
		}},
		{"idealo_search", func() (*Response, error) { return client.IdealoSearch(ctx, &IdealoSearchParams{Query: "maison"}) }},
		{"ign_article", func() (*Response, error) {
			return client.IgnArticle(ctx, &IgnArticleParams{Query: "https://fr.ign.com/fortnite/94511/fortnite-infinite-lance-un-nouvelle-ere-avec-des-changements-majeurs-au-gameplay-presentes-dans-le-t"})
		}},
		{"ign_search", func() (*Response, error) { return client.IgnSearch(ctx, &IgnSearchParams{}) }},
		{"ikea_product", func() (*Response, error) {
			return client.IkeaProduct(ctx, &IkeaProductParams{Query: "https://www.ikea.com/fr/fr/p/gladhoejden-bureau-assis-debout-blanc-30493939/"})
		}},
		{"ikea_search", func() (*Response, error) {
			return client.IkeaSearch(ctx, &IkeaSearchParams{Query: "https://www.ikea.com/fr/fr/search/?q=meuble"})
		}},
		{"immobilienscout24_property", func() (*Response, error) {
			return client.Immobilienscout24Property(ctx, &Immobilienscout24PropertyParams{Query: "168052908"})
		}},
		{"immobilienscout24_search", func() (*Response, error) {
			return client.Immobilienscout24Search(ctx, &Immobilienscout24SearchParams{Query: "berlin/berlin"})
		}},
		{"immoscout24ch_search", func() (*Response, error) {
			return client.Immoscout24chSearch(ctx, &Immoscout24chSearchParams{Query: "zurich"})
		}},
		{"immowelt_property", func() (*Response, error) {
			return client.ImmoweltProperty(ctx, &ImmoweltPropertyParams{Query: "https://www.immowelt.de/expose/65de0309-bf41-48ce-86fd-6a3441fd0487"})
		}},
		{"immowelt_search", func() (*Response, error) {
			return client.ImmoweltSearch(ctx, &ImmoweltSearchParams{Query: "https://www.immowelt.de/suche/mieten/wohnung/deutschland/ad02de1"})
		}},
		{"imoveisweb_property", func() (*Response, error) {
			return client.ImoveiswebProperty(ctx, &ImoveiswebPropertyParams{Query: "https://www.imoveisweb.com.br/imoveis/casas/3151/"})
		}},
		{"imoveisweb_search", func() (*Response, error) {
			return client.ImoveiswebSearch(ctx, &ImoveiswebSearchParams{Query: "casas"})
		}},
		{"indeed_company_info", func() (*Response, error) {
			return client.IndeedCompanyInfo(ctx, &IndeedCompanyInfoParams{Query: "Proman-1"})
		}},
		{"indeed_company_search", func() (*Response, error) {
			return client.IndeedCompanySearch(ctx, &IndeedCompanySearchParams{Query: "airbus"})
		}},
		{"indeed_job_info", func() (*Response, error) {
			return client.IndeedJobInfo(ctx, &IndeedJobInfoParams{Query: "585181841cb618e0"})
		}},
		{"indeed_job_salary", func() (*Response, error) {
			return client.IndeedJobSalary(ctx, &IndeedJobSalaryParams{Query: "ingénieur-etudes-et-développement"})
		}},
		{"indeed_job_search", func() (*Response, error) {
			return client.IndeedJobSearch(ctx, &IndeedJobSearchParams{Query: "developpeur python"})
		}},
		{"independent_article", func() (*Response, error) {
			return client.IndependentArticle(ctx, &IndependentArticleParams{Query: "https://www.independent.co.uk/sport/football/man-city-guilty-verdict-appeal-premier-league-full-decision-b3097547.html"})
		}},
		{"independent_search", func() (*Response, error) { return client.IndependentSearch(ctx, &IndependentSearchParams{}) }},
		{"indiehackers_product", func() (*Response, error) {
			return client.IndiehackersProduct(ctx, &IndiehackersProductParams{Query: "bannerbear"})
		}},
		{"indiehackers_search", func() (*Response, error) {
			return client.IndiehackersSearch(ctx, &IndiehackersSearchParams{Query: "bannerbear"})
		}},
		{"inet_product", func() (*Response, error) {
			return client.InetProduct(ctx, &InetProductParams{Query: "4306287. A search link returns 400."})
		}},
		{"inet_search", func() (*Response, error) { return client.InetSearch(ctx, &InetSearchParams{Query: "test"}) }},
		{"inkstick_article", func() (*Response, error) {
			return client.InkstickArticle(ctx, &InkstickArticleParams{Query: "https://inkstickmedia.com/behind-the-persistent-myth-of-the-us-armys-patriot-missiles/"})
		}},
		{"inkstick_search", func() (*Response, error) { return client.InkstickSearch(ctx, &InkstickSearchParams{}) }},
		{"inman_article", func() (*Response, error) {
			return client.InmanArticle(ctx, &InmanArticleParams{Query: "https://www.inman.com"})
		}},
		{"inman_search", func() (*Response, error) { return client.InmanSearch(ctx, &InmanSearchParams{}) }},
		{"inmuebles24_ad", func() (*Response, error) {
			return client.Inmuebles24Ad(ctx, &Inmuebles24AdParams{Query: "https://www.inmuebles24.com/propiedades/clasificado/veclapin-pent-house-venta-col.-polanco-iv-seccion-148665811.html"})
		}},
		{"inmuebles24_search", func() (*Response, error) {
			return client.Inmuebles24Search(ctx, &Inmuebles24SearchParams{Query: "departamentos en venta en ciudad de mexico"})
		}},
		{"insideclimatenews_article", func() (*Response, error) {
			return client.InsideclimatenewsArticle(ctx, &InsideclimatenewsArticleParams{Query: "https://insideclimatenews.org/news/06122026/plastic-waste-burning-pollution/"})
		}},
		{"insideclimatenews_search", func() (*Response, error) {
			return client.InsideclimatenewsSearch(ctx, &InsideclimatenewsSearchParams{})
		}},
		{"instagram_post_info", func() (*Response, error) {
			return client.InstagramPostInfo(ctx, &InstagramPostInfoParams{Query: "https://www.instagram.com/p/CshTQQlMGMl"})
		}},
		{"instagram_user_info", func() (*Response, error) {
			return client.InstagramUserInfo(ctx, &InstagramUserInfoParams{Query: "https://www.instagram.com/example-user/"})
		}},
		{"intermarche_product", func() (*Response, error) {
			return client.IntermarcheProduct(ctx, &IntermarcheProductParams{Query: "https://www.intermarche.com/produit/flan-patissier-cuit-&-dore-au-four/3250391522828", ShopID: "11301"})
		}},
		{"intermarche_search", func() (*Response, error) {
			return client.IntermarcheSearch(ctx, &IntermarcheSearchParams{Query: "lait", ShopID: "11301"})
		}},
		{"intersport_product", func() (*Response, error) {
			return client.IntersportProduct(ctx, &IntersportProductParams{Query: "https://www.intersport.fr/blancetvert-chaussures_de_running_homme_pegasus_plus2-nike-p-IM2541~VZE/"})
		}},
		{"intersport_search", func() (*Response, error) { return client.IntersportSearch(ctx, &IntersportSearchParams{Query: "nike"}) }},
		{"jamesedition_property", func() (*Response, error) {
			return client.JameseditionProperty(ctx, &JameseditionPropertyParams{Query: "test"})
		}},
		{"jamesedition_search", func() (*Response, error) {
			return client.JameseditionSearch(ctx, &JameseditionSearchParams{Query: "villa"})
		}},
		{"jeuneafrique_article", func() (*Response, error) {
			return client.JeuneafriqueArticle(ctx, &JeuneafriqueArticleParams{Query: "https://www.jeuneafrique.com/1868187/politique/sahel-pourquoi-neuf-pays-europeens-veulent-renouer-avec-laes-contre-lavis-de-paris/"})
		}},
		{"jeuneafrique_search", func() (*Response, error) { return client.JeuneafriqueSearch(ctx, &JeuneafriqueSearchParams{}) }},
		{"jeuxvideo_article", func() (*Response, error) {
			return client.JeuxvideoArticle(ctx, &JeuxvideoArticleParams{Query: "https://www.jeuxvideo.com/news/2115685/carte-gta-6-quelle-interactive-map-de-vice-city-et-de-leonida-utiliser.htm"})
		}},
		{"jeuxvideo_search", func() (*Response, error) { return client.JeuxvideoSearch(ctx, &JeuxvideoSearchParams{}) }},
		{"jobs", func() (*Response, error) { return client.Jobs(ctx, &JobsParams{ID: "test"}) }},
		{"jofogas_ad", func() (*Response, error) {
			return client.JofogasAd(ctx, &JofogasAdParams{Query: "https://www.jofogas.hu/budapest/Iphone_Duo___A_Legnagyobb_Tarhely_2TB_Az_1_TB_Aron______Garancia_Feher_162867450.htm"})
		}},
		{"jofogas_search", func() (*Response, error) { return client.JofogasSearch(ctx, &JofogasSearchParams{Query: "iphone"}) }},
		{"joybuy_product", func() (*Response, error) { return client.JoybuyProduct(ctx, &JoybuyProductParams{Query: "test"}) }},
		{"joybuy_search", func() (*Response, error) { return client.JoybuySearch(ctx, &JoybuySearchParams{Query: "test"}) }},
		{"kffhealthnews_article", func() (*Response, error) {
			return client.KffhealthnewsArticle(ctx, &KffhealthnewsArticleParams{Query: "https://kffhealthnews.org/news/mifepristone-medication-abortion-pill-trump-fda/"})
		}},
		{"kffhealthnews_search", func() (*Response, error) { return client.KffhealthnewsSearch(ctx, &KffhealthnewsSearchParams{}) }},
		{"kick_user_info", func() (*Response, error) {
			return client.KickUserInfo(ctx, &KickUserInfoParams{Query: "https://kick.com/example-user"})
		}},
		{"kijiji_ad", func() (*Response, error) {
			return client.KijijiAd(ctx, &KijijiAdParams{Query: "https://www.kijiji.ca/v-cell-phone-accessories/city-of-toronto/nateroso-iphone-16-case-cute-bear-honey-design/1745477275"})
		}},
		{"kijiji_search", func() (*Response, error) {
			return client.KijijiSearch(ctx, &KijijiSearchParams{Query: "https://www.kijiji.ca/b-bikes/city-of-toronto/c644l1700273"})
		}},
		{"kleinanzeigen_ad", func() (*Response, error) {
			return client.KleinanzeigenAd(ctx, &KleinanzeigenAdParams{Query: "https://www.kleinanzeigen.de/s-anzeige/luftpumpe-minipumpe-fahrrad/3597539896-217-15395"})
		}},
		{"kleinanzeigen_search", func() (*Response, error) {
			return client.KleinanzeigenSearch(ctx, &KleinanzeigenSearchParams{Query: "fahrrad"})
		}},
		{"komplett_product", func() (*Response, error) {
			return client.KomplettProduct(ctx, &KomplettProductParams{Query: "https://www.komplett.no/product/1343855/mobil-tablets-klokker/mobiltelefoner/iphone-18-pro-256gb-burgundy"})
		}},
		{"komplett_search", func() (*Response, error) { return client.KomplettSearch(ctx, &KomplettSearchParams{Query: "iphone"}) }},
		{"koreaherald_article", func() (*Response, error) {
			return client.KoreaheraldArticle(ctx, &KoreaheraldArticleParams{Query: "https://www.koreaherald.com/article/10960367"})
		}},
		{"koreaherald_search", func() (*Response, error) { return client.KoreaheraldSearch(ctx, &KoreaheraldSearchParams{}) }},
		{"kotaku_article", func() (*Response, error) {
			return client.KotakuArticle(ctx, &KotakuArticleParams{Query: "https://kotaku.com/queens-domain-has-the-worst-mimic-monster-ive-ever-seen-in-a-video-game-2001004200"})
		}},
		{"kotaku_search", func() (*Response, error) { return client.KotakuSearch(ctx, &KotakuSearchParams{}) }},
		{"krebs_article", func() (*Response, error) {
			return client.KrebsArticle(ctx, &KrebsArticleParams{Query: "https://krebsonsecurity.com/2026/12/lawmakers-probe-data-security-at-id-verification-firms/"})
		}},
		{"krebs_search", func() (*Response, error) { return client.KrebsSearch(ctx, &KrebsSearchParams{}) }},
		{"kroger_product", func() (*Response, error) {
			return client.KrogerProduct(ctx, &KrogerProductParams{Query: "0001111040101"})
		}},
		{"kroger_search", func() (*Response, error) { return client.KrogerSearch(ctx, &KrogerSearchParams{Query: "milk"}) }},
		{"lacroix_article", func() (*Response, error) {
			return client.LacroixArticle(ctx, &LacroixArticleParams{Query: "https://www.la-croix.com/Monde/Ameriques/Le-Bresil-pays-secoue-affaires-corruption"})
		}},
		{"lacroix_search", func() (*Response, error) { return client.LacroixSearch(ctx, &LacroixSearchParams{}) }},
		{"lamudi_ad", func() (*Response, error) {
			return client.LamudiAd(ctx, &LamudiAdParams{Query: "https://www.lamudi.com.ph/property/41032-73-626c638217d1-1d2a-1985488-907f-7802"})
		}},
		{"lamudi_search", func() (*Response, error) { return client.LamudiSearch(ctx, &LamudiSearchParams{}) }},
		{"latimes_article", func() (*Response, error) {
			return client.LatimesArticle(ctx, &LatimesArticleParams{Query: "https://www.latimes.com/world-nation/story/2026-12-06/senate-democratic-leader-chuck-schumer-wont-run-in-2028-ending-career-thats-shaped-his-party"})
		}},
		{"latimes_search", func() (*Response, error) { return client.LatimesSearch(ctx, &LatimesSearchParams{}) }},
		{"launchingnext_search", func() (*Response, error) {
			return client.LaunchingnextSearch(ctx, &LaunchingnextSearchParams{Query: "ai"})
		}},
		{"launchingnext_startup", func() (*Response, error) {
			return client.LaunchingnextStartup(ctx, &LaunchingnextStartupParams{Query: "https://www.launchingnext.com/s/geoutil-com/199876/"})
		}},
		{"leboncoin_ad", func() (*Response, error) { return client.LeboncoinAd(ctx, &LeboncoinAdParams{Query: "3012186547"}) }},
		{"leboncoin_search", func() (*Response, error) {
			return client.LeboncoinSearch(ctx, &LeboncoinSearchParams{Query: "https://www.leboncoin.fr/c/offres_d_emploi?locations=Paris_75015__48.84105_2.29926_2747"})
		}},
		{"leboncoin_search_api", func() (*Response, error) { return client.LeboncoinSearchAPI(ctx, &LeboncoinSearchAPIParams{}) }},
		{"lefigaro_article", func() (*Response, error) {
			return client.LefigaroArticle(ctx, &LefigaroArticleParams{Query: "https://immobilier.lefigaro.fr/article/notre-apport-etait-beaucoup-trop-juste-comment-ils-sont-devenus-proprietaires-sans-passer-par-les-banques-20261205"})
		}},
		{"lefigaro_search", func() (*Response, error) { return client.LefigaroSearch(ctx, &LefigaroSearchParams{}) }},
		{"lego_product", func() (*Response, error) { return client.LegoProduct(ctx, &LegoProductParams{Query: "test"}) }},
		{"lego_search", func() (*Response, error) { return client.LegoSearch(ctx, &LegoSearchParams{Query: "test"}) }},
		{"lemonde_article", func() (*Response, error) {
			return client.LemondeArticle(ctx, &LemondeArticleParams{Query: "https://www.lemonde.fr/planete/article/2026/12/06/jo-d-hiver-2030-des-associations-de-defense-de-l-environnement-demandent-l-annulation-de-la-carte-des-sites-retenus-pour-les-epreuves_6818832_3244.html"})
		}},
		{"lemonde_search", func() (*Response, error) { return client.LemondeSearch(ctx, &LemondeSearchParams{}) }},
		{"lenovo_product", func() (*Response, error) {
			return client.LenovoProduct(ctx, &LenovoProductParams{Query: "https://www.lenovo.com/fr/fr/p/workstations/thinkstationp/thinkstation-p5-gen-2-intel-tower-workstation/len102s0024"})
		}},
		{"lenovo_search", func() (*Response, error) { return client.LenovoSearch(ctx, &LenovoSearchParams{Query: "thinkpad"}) }},
		{"leparisien_article", func() (*Response, error) {
			return client.LeparisienArticle(ctx, &LeparisienArticleParams{Query: "https://www.leparisien.fr/elections/presidentielle/capitalisme-algorithmique-attaques-contre-melenchon-proportionnelle-ce-quil-faut-retenir-du-premier-grand-meeting-de-raphael-glucksmann-06-12-2026-HCNICXIUERESTI2SLLJWJ7FA4U.php"})
		}},
		{"leparisien_search", func() (*Response, error) { return client.LeparisienSearch(ctx, &LeparisienSearchParams{}) }},
		{"lequipe_article", func() (*Response, error) {
			return client.LequipeArticle(ctx, &LequipeArticleParams{Query: "https://www.lequipe.fr/stories/retro/2026"})
		}},
		{"lequipe_search", func() (*Response, error) { return client.LequipeSearch(ctx, &LequipeSearchParams{}) }},
		{"leroymerlin_product", func() (*Response, error) {
			return client.LeroymerlinProduct(ctx, &LeroymerlinProductParams{Query: "https://www.leroymerlin.fr/produits/bobine-soudure-63378273.html"})
		}},
		{"leroymerlin_search", func() (*Response, error) {
			return client.LeroymerlinSearch(ctx, &LeroymerlinSearchParams{Query: "perceuse"})
		}},
		{"lesechos_article", func() (*Response, error) {
			return client.LesechosArticle(ctx, &LesechosArticleParams{Query: "https://www.lesechos.fr/politique-societe/politique/presidentielle-2027-philippe-attal-et-retailleau-daccord-pour-debattre-devant-les-parlementaires-la-pression-monte-sur-lisnard-2266411"})
		}},
		{"lesechos_search", func() (*Response, error) { return client.LesechosSearch(ctx, &LesechosSearchParams{}) }},
		{"lexpress_article", func() (*Response, error) {
			return client.LexpressArticle(ctx, &LexpressArticleParams{Query: "https://www.lexpress.fr/monde/europe/roman-dobrokhotov-journaliste-dinvestigation-russe-je-doute-que-le-fsb-reste-entierement-loyal-a-TT4MTIPYVFGKHJ4IPTIVKJXGHA/"})
		}},
		{"lexpress_search", func() (*Response, error) { return client.LexpressSearch(ctx, &LexpressSearchParams{}) }},
		{"lidl_product", func() (*Response, error) { return client.LidlProduct(ctx, &LidlProductParams{Query: "100397447"}) }},
		{"lidl_search", func() (*Response, error) { return client.LidlSearch(ctx, &LidlSearchParams{Query: "perceuse"}) }},
		{"linkedin_company_info", func() (*Response, error) { return client.LinkedinCompanyInfo(ctx, &LinkedinCompanyInfoParams{}) }},
		{"linkedin_job_count", func() (*Response, error) { return client.LinkedinJobCount(ctx, &LinkedinJobCountParams{}) }},
		{"linkedin_job_info", func() (*Response, error) {
			return client.LinkedinJobInfo(ctx, &LinkedinJobInfoParams{Query: "https://www.linkedin.com/jobs/view/4390885746"})
		}},
		{"linkedin_job_search", func() (*Response, error) { return client.LinkedinJobSearch(ctx, &LinkedinJobSearchParams{}) }},
		{"linkedin_job_suggest", func() (*Response, error) {
			return client.LinkedinJobSuggest(ctx, &LinkedinJobSuggestParams{Query: "Air"})
		}},
		{"linkedin_post_info", func() (*Response, error) {
			return client.LinkedinPostInfo(ctx, &LinkedinPostInfoParams{Query: "https://www.linkedin.com/posts/tanyalindsay_we-have-been-building-a-web3-gaming-platform-activity-7027826235833520128-m0GW"})
		}},
		{"linkedin_product_info", func() (*Response, error) {
			return client.LinkedinProductInfo(ctx, &LinkedinProductInfoParams{Query: "https://www.linkedin.com/products/15five"})
		}},
		{"linkedin_profile_info", func() (*Response, error) {
			return client.LinkedinProfileInfo(ctx, &LinkedinProfileInfoParams{Query: "https://www.linkedin.com/in/example-user"})
		}},
		{"linkedinadlibrary_ad", func() (*Response, error) {
			return client.LinkedinadlibraryAd(ctx, &LinkedinadlibraryAdParams{Query: "https://www.linkedin.com/ad-library/detail/1585536544"})
		}},
		{"linkedinadlibrary_search", func() (*Response, error) {
			return client.LinkedinadlibrarySearch(ctx, &LinkedinadlibrarySearchParams{})
		}},
		{"lobs_article", func() (*Response, error) {
			return client.LobsArticle(ctx, &LobsArticleParams{Query: "https://www.nouvelobs.com/societe/20261206.OBS158297/telethon-crash-d-un-f-16-en-iran-bras-de-fer-entre-melenchon-et-bfmtv-les-cinq-infos-a-retenir-du-week-end.html"})
		}},
		{"lobs_search", func() (*Response, error) { return client.LobsSearch(ctx, &LobsSearchParams{}) }},
		{"loopnet_property", func() (*Response, error) { return client.LoopnetProperty(ctx, &LoopnetPropertyParams{Query: "test"}) }},
		{"loopnet_search", func() (*Response, error) {
			return client.LoopnetSearch(ctx, &LoopnetSearchParams{Query: "New York, NY"})
		}},
		{"macys_product", func() (*Response, error) { return client.MacysProduct(ctx, &MacysProductParams{Query: "test"}) }},
		{"macys_search", func() (*Response, error) { return client.MacysSearch(ctx, &MacysSearchParams{Query: "test"}) }},
		{"maersk_tracking", func() (*Response, error) {
			return client.MaerskTracking(ctx, &MaerskTrackingParams{Query: "MMAU1155207"})
		}},
		{"mango_product", func() (*Response, error) { return client.MangoProduct(ctx, &MangoProductParams{Query: "test"}) }},
		{"mango_search", func() (*Response, error) { return client.MangoSearch(ctx, &MangoSearchParams{Query: "test"}) }},
		{"manomano_product", func() (*Response, error) {
			return client.ManomanoProduct(ctx, &ManomanoProductParams{Query: "https://www.manomano.fr/p/perceuse-visseuse-lxt-makita-18-v-3-ah-84523637?product_id=158588345"})
		}},
		{"manomano_product_offer", func() (*Response, error) {
			return client.ManomanoProductOffer(ctx, &ManomanoProductOfferParams{Query: "158588345"})
		}},
		{"manomano_search", func() (*Response, error) {
			return client.ManomanoSearch(ctx, &ManomanoSearchParams{Query: "https://www.manomano.fr/perceuse-1146"})
		}},
		{"marianne_article", func() (*Response, error) {
			return client.MarianneArticle(ctx, &MarianneArticleParams{Query: "https://www.marianne.net/culture/laurent-baffie-je-deteste-les-asterix-publies-apres-albert-uderzo"})
		}},
		{"marianne_search", func() (*Response, error) { return client.MarianneSearch(ctx, &MarianneSearchParams{}) }},
		{"marketingdive_article", func() (*Response, error) {
			return client.MarketingdiveArticle(ctx, &MarketingdiveArticleParams{Query: "https://www.marketingdive.com/news/abercrombie-fitch-casts-real-life-off-campus-couple-for-holiday-campaig/876264/"})
		}},
		{"marketingdive_search", func() (*Response, error) { return client.MarketingdiveSearch(ctx, &MarketingdiveSearchParams{}) }},
		{"marktplaats_ad", func() (*Response, error) {
			return client.MarktplaatsAd(ctx, &MarktplaatsAdParams{Query: "https://www.marktplaats.nl/v/fietsen-en-brommers/elektrische-fietsen/a1532852892-koga-e-nova-evo-pt-pro-maat-l"})
		}},
		{"marktplaats_search", func() (*Response, error) {
			return client.MarktplaatsSearch(ctx, &MarktplaatsSearchParams{Query: "fiets"})
		}},
		{"mascus_ad", func() (*Response, error) {
			return client.MascusAd(ctx, &MascusAdParams{Query: "https://www.mascus.fr/travaux-publics/broyeur-dechets/doppstadt-ak-435-profi/hocmgmfi.html"})
		}},
		{"mascus_search", func() (*Response, error) {
			return client.MascusSearch(ctx, &MascusSearchParams{Query: "https://www.mascus.be/bouw/graafmachines/be,country.html"})
		}},
		{"mediamarkt_product", func() (*Response, error) {
			return client.MediamarktProduct(ctx, &MediamarktProductParams{Query: "https://www.mediamarkt.ch/fr/product/_apple-iphone-15-2203371.html"})
		}},
		{"mediamarkt_search", func() (*Response, error) {
			return client.MediamarktSearch(ctx, &MediamarktSearchParams{Query: "iphone"})
		}},
		{"mekonomen_product", func() (*Response, error) {
			return client.MekonomenProduct(ctx, &MekonomenProductParams{Query: "https://www.mekonomen.se/oljefilter-mahle-12669993"})
		}},
		{"mekonomen_search", func() (*Response, error) {
			return client.MekonomenSearch(ctx, &MekonomenSearchParams{Query: "oljefilter"})
		}},
		{"mercari_item", func() (*Response, error) {
			return client.MercariItem(ctx, &MercariItemParams{Query: "https://jp.mercari.com/item/m34774590155"})
		}},
		{"mercari_search", func() (*Response, error) {
			return client.MercariSearch(ctx, &MercariSearchParams{Query: "https://japan.us.mercari.com/en/search?keyword=dz"})
		}},
		{"microlaunch_product", func() (*Response, error) {
			return client.MicrolaunchProduct(ctx, &MicrolaunchProductParams{Query: "https://microlaunch.net/p/koru"})
		}},
		{"microlaunch_search", func() (*Response, error) {
			return client.MicrolaunchSearch(ctx, &MicrolaunchSearchParams{Query: "notes"})
		}},
		{"micromania_product", func() (*Response, error) {
			return client.MicromaniaProduct(ctx, &MicromaniaProductParams{Query: "162114"})
		}},
		{"micromania_search", func() (*Response, error) {
			return client.MicromaniaSearch(ctx, &MicromaniaSearchParams{Query: "zelda"})
		}},
		{"milanuncios_search", func() (*Response, error) {
			return client.MilanunciosSearch(ctx, &MilanunciosSearchParams{Query: "bicicleta"})
		}},
		{"mobile_ad", func() (*Response, error) { return client.MobileAd(ctx, &MobileAdParams{Query: "455111824"}) }},
		{"mobile_search", func() (*Response, error) { return client.MobileSearch(ctx, &MobileSearchParams{Query: "20100"}) }},
		{"mongabay_article", func() (*Response, error) {
			return client.MongabayArticle(ctx, &MongabayArticleParams{Query: "https://news.mongabay.com/short-article/2026/12/world-soil-day-sustainability-for-the-soil-that-sustains-us/"})
		}},
		{"mongabay_search", func() (*Response, error) { return client.MongabaySearch(ctx, &MongabaySearchParams{}) }},
		{"morele_product", func() (*Response, error) {
			return client.MoreleProduct(ctx, &MoreleProductParams{Query: "https://www.morele.net/laptop-lenovo-thinkbook-15-iil-20sm000fpb-6721152/"})
		}},
		{"morele_search", func() (*Response, error) { return client.MoreleSearch(ctx, &MoreleSearchParams{Query: "laptop"}) }},
		{"motherjones_article", func() (*Response, error) {
			return client.MotherjonesArticle(ctx, &MotherjonesArticleParams{Query: "https://www.motherjones.com/environment/2026/12/war-gaming-role-playing-simulation-scenario-climate-experts-amoc-current-collapse-effects/"})
		}},
		{"motherjones_search", func() (*Response, error) { return client.MotherjonesSearch(ctx, &MotherjonesSearchParams{}) }},
		{"motor1_article", func() (*Response, error) {
			return client.Motor1Article(ctx, &Motor1ArticleParams{Query: "https://www.motor1.com/news/817916/2027-nissan-skyline-camouflaged-prototype/"})
		}},
		{"motor1_search", func() (*Response, error) { return client.Motor1Search(ctx, &Motor1SearchParams{}) }},
		{"mrbricolage_suggest", func() (*Response, error) {
			return client.MrbricolageSuggest(ctx, &MrbricolageSuggestParams{Query: "marteau"})
		}},
		{"msc_search", func() (*Response, error) { return client.MscSearch(ctx, &MscSearchParams{}) }},
		{"myntra_product", func() (*Response, error) {
			return client.MyntraProduct(ctx, &MyntraProductParams{Query: "https://www.myntra.com/casual-shoes/hrx+by+hrithik+roshan/hrx-by-hrithik-roshan-unisex-back-to-school-shoes/29553912/buy"})
		}},
		{"myntra_search", func() (*Response, error) { return client.MyntraSearch(ctx, &MyntraSearchParams{Query: "shoes"}) }},
		{"nationalmortgagenews_article", func() (*Response, error) {
			return client.NationalmortgagenewsArticle(ctx, &NationalmortgagenewsArticleParams{Query: "https://www.nationalmortgagenews.com/opinion/2023-24-dscr-vintages-are-souring-rethink-who-services-them"})
		}},
		{"nationalmortgagenews_search", func() (*Response, error) {
			return client.NationalmortgagenewsSearch(ctx, &NationalmortgagenewsSearchParams{})
		}},
		{"nbcnews_article", func() (*Response, error) {
			return client.NbcnewsArticle(ctx, &NbcnewsArticleParams{Query: "https://www.nbcnews.com/politics/2028-election/2028-dress-rehearsal-democratic-governors-unite-point-one-president-rcna612363"})
		}},
		{"nbcnews_search", func() (*Response, error) { return client.NbcnewsSearch(ctx, &NbcnewsSearchParams{}) }},
		{"newegg_product", func() (*Response, error) {
			return client.NeweggProduct(ctx, &NeweggProductParams{Query: "N82E16823126188"})
		}},
		{"newegg_search", func() (*Response, error) {
			return client.NeweggSearch(ctx, &NeweggSearchParams{Query: "logitech keyboard"})
		}},
		{"news24_article", func() (*Response, error) {
			return client.News24Article(ctx, &News24ArticleParams{Query: "https://www.news24.com/politics/ramokgopas-call-for-early-anc-conference-is-a-red-herring-her-colleagues-say-20261206-0944"})
		}},
		{"news24_search", func() (*Response, error) { return client.News24Search(ctx, &News24SearchParams{}) }},
		{"newsweek_article", func() (*Response, error) {
			return client.NewsweekArticle(ctx, &NewsweekArticleParams{Query: "https://www.newsweek.com/political-indoctrination-public-schools-civics-education-12795472"})
		}},
		{"newsweek_search", func() (*Response, error) { return client.NewsweekSearch(ctx, &NewsweekSearchParams{}) }},
		{"nike_product", func() (*Response, error) { return client.NikeProduct(ctx, &NikeProductParams{Query: "test"}) }},
		{"northdata_company", func() (*Response, error) {
			return client.NorthdataCompany(ctx, &NorthdataCompanyParams{Query: "Maison Boinaud"})
		}},
		{"northdata_search", func() (*Response, error) { return client.NorthdataSearch(ctx, &NorthdataSearchParams{Query: "BMW"}) }},
		{"nos_article", func() (*Response, error) {
			return client.NosArticle(ctx, &NosArticleParams{Query: "https://nos.nl/artikel/2642570-verstappen-wint-seizoensfinale-in-abu-dhabi-dankzij-inhaalactie-in-voorlaatste-ronde"})
		}},
		{"nos_search", func() (*Response, error) { return client.NosSearch(ctx, &NosSearchParams{}) }},
		{"novethic_article", func() (*Response, error) {
			return client.NovethicArticle(ctx, &NovethicArticleParams{Query: "https://www.novethic.fr/environnement/transition-energetique/2050-la-france-a-les-moyens-datteindre-la-neutralite-carbone-avec-ou-sans-nouveau-nucleaire"})
		}},
		{"novethic_search", func() (*Response, error) { return client.NovethicSearch(ctx, &NovethicSearchParams{}) }},
		{"npi_provider", func() (*Response, error) { return client.NPIProvider(ctx, &NPIProviderParams{Query: "test"}) }},
		{"npi_search", func() (*Response, error) { return client.NPISearch(ctx, &NPISearchParams{}) }},
		{"npr_article", func() (*Response, error) {
			return client.NprArticle(ctx, &NprArticleParams{Query: "https://www.npr.org/2026/12/06/nx-s1-6064107/israel-new-prime-minister-eisenkot"})
		}},
		{"npr_search", func() (*Response, error) { return client.NprSearch(ctx, &NprSearchParams{}) }},
		{"nypost_article", func() (*Response, error) {
			return client.NypostArticle(ctx, &NypostArticleParams{Query: "https://nypost.com/2026/12/06/us-news/new-york-sen-chuck-schumer-to-retire-in-2028-its-time-to-pass-the-torch/"})
		}},
		{"nypost_search", func() (*Response, error) { return client.NypostSearch(ctx, &NypostSearchParams{}) }},
		{"oceanio_search", func() (*Response, error) { return client.OceanioSearch(ctx, &OceanioSearchParams{Query: "google.com"}) }},
		{"offerup_search", func() (*Response, error) { return client.OfferupSearch(ctx, &OfferupSearchParams{Query: "bike"}) }},
		{"olx_ad", func() (*Response, error) {
			return client.OlxAd(ctx, &OlxAdParams{Query: "https://sp.olx.com.br/grande-campinas/games/consoles-de-video-game/playstation-2-fat-destrav-lindo-leitor-novo-1553134354"})
		}},
		{"olx_search", func() (*Response, error) { return client.OlxSearch(ctx, &OlxSearchParams{Query: "playstation 2"}) }},
		{"openhunts_product", func() (*Response, error) {
			return client.OpenhuntsProduct(ctx, &OpenhuntsProductParams{Query: "ai-agents-marketplace"})
		}},
		{"openhunts_search", func() (*Response, error) {
			return client.OpenhuntsSearch(ctx, &OpenhuntsSearchParams{Query: "https://openhunts.com/"})
		}},
		{"opisto_product", func() (*Response, error) {
			return client.OpistoProduct(ctx, &OpistoProductParams{Query: "https://www.opisto.com/es/auto/ficha-del-producto/132838597/alternador-mercedes-benz-clase-c"})
		}},
		{"opisto_search", func() (*Response, error) { return client.OpistoSearch(ctx, &OpistoSearchParams{Query: "A6421540402"}) }},
		{"oscaro_product", func() (*Response, error) {
			return client.OscaroProduct(ctx, &OscaroProductParams{Query: "https://www.oscaro.com/huile-moteur-motul-102208-15213891-1862-p"})
		}},
		{"oscaro_search", func() (*Response, error) { return client.OscaroSearch(ctx, &OscaroSearchParams{Query: "moteur ai"}) }},
		{"ouestfrance_article", func() (*Response, error) {
			return client.OuestfranceArticle(ctx, &OuestfranceArticleParams{Query: "https://www.ouest-france.fr/leditiondusoir/2026-12-04/comment-fabrique-t-on-le-sucre-on-a-visite-l-une-des-19-usines-francaises-voici-les-secrets-d-une-recette-inchangee-depuis-200-ans-2089cbff-84ff-4c2f-b57a-4768c710c90d"})
		}},
		{"ouestfrance_search", func() (*Response, error) { return client.OuestfranceSearch(ctx, &OuestfranceSearchParams{}) }},
		{"ovoko_ad", func() (*Response, error) {
			return client.OvokoAd(ctx, &OvokoAdParams{Query: "https://rrr.lt/en/used-part/gak17092-17427526824-bmw-5-e60-e61-electric-radiator-cooling-fan"})
		}},
		{"ovoko_search", func() (*Response, error) {
			return client.OvokoSearch(ctx, &OvokoSearchParams{Query: "https://rrr.lt/en/search?q=17427526824"})
		}},
		{"owler_company_info", func() (*Response, error) {
			return client.OwlerCompanyInfo(ctx, &OwlerCompanyInfoParams{Query: "https://owler.com/company/tesla"})
		}},
		{"owler_search", func() (*Response, error) { return client.OwlerSearch(ctx, &OwlerSearchParams{Query: "tesla"}) }},
		{"pagesjaunes_page_info", func() (*Response, error) {
			return client.PagesjaunesPageInfo(ctx, &PagesjaunesPageInfoParams{Query: "https://www.pagesjaunes.fr/pros/56824689"})
		}},
		{"pagesjaunes_search", func() (*Response, error) {
			return client.PagesjaunesSearch(ctx, &PagesjaunesSearchParams{Query: "https://www.pagesjaunes.fr/annuaire/chercherlespros?quoiqui=Dentiste&ou=Toulouse+(31000)&univers=pagesjaunes&idOu="})
		}},
		{"patreon_profile_info", func() (*Response, error) {
			return client.PatreonProfileInfo(ctx, &PatreonProfileInfoParams{Query: "https://www.patreon.com/example-user"})
		}},
		{"patreon_search", func() (*Response, error) { return client.PatreonSearch(ctx, &PatreonSearchParams{Query: "creator"}) }},
		{"pcgamer_article", func() (*Response, error) {
			return client.PcgamerArticle(ctx, &PcgamerArticleParams{Query: "https://www.pcgamer.com/black-friday-gaming-pc-deals/"})
		}},
		{"pcgamer_search", func() (*Response, error) { return client.PcgamerSearch(ctx, &PcgamerSearchParams{}) }},
		{"peerlist_launch", func() (*Response, error) {
			return client.PeerlistLaunch(ctx, &PeerlistLaunchParams{Query: "https://peerlist.io/pvkarty/project/ext-watch"})
		}},
		{"peerlist_search", func() (*Response, error) {
			return client.PeerlistSearch(ctx, &PeerlistSearchParams{Query: "https://peerlist.io/launchpad/2026/week/42"})
		}},
		{"petsmart_product", func() (*Response, error) {
			return client.PetsmartProduct(ctx, &PetsmartProductParams{Query: "https://www.petsmart.com/dog/food/dry-food/purina-pro-plan-sensitive-skin-and-stomach-dry-dog-food-adult-salmon-and-rice-formula-digestive-health-36648.html"})
		}},
		{"petsmart_search", func() (*Response, error) { return client.PetsmartSearch(ctx, &PetsmartSearchParams{Query: "dog food"}) }},
		{"picard_product", func() (*Response, error) { return client.PicardProduct(ctx, &PicardProductParams{Query: "050314"}) }},
		{"picard_search", func() (*Response, error) { return client.PicardSearch(ctx, &PicardSearchParams{Query: "patate douce"}) }},
		{"pinterest_user_info", func() (*Response, error) {
			return client.PinterestUserInfo(ctx, &PinterestUserInfoParams{Query: "https://www.pinterest.com/username"})
		}},
		{"pitchbook_company_info", func() (*Response, error) {
			return client.PitchbookCompanyInfo(ctx, &PitchbookCompanyInfoParams{Query: "11062-99"})
		}},
		{"pitchbook_search", func() (*Response, error) { return client.PitchbookSearch(ctx, &PitchbookSearchParams{Query: "airbus"}) }},
		{"pointp_product", func() (*Response, error) {
			return client.PointpProduct(ctx, &PointpProductParams{Query: "https://www.pointp.fr/p/platre-isolation-ite/laine-de-verre-a-souffler-thermo-loft-knauf-insulation-sac-16-A3334230"})
		}},
		{"pointp_search", func() (*Response, error) { return client.PointpSearch(ctx, &PointpSearchParams{Query: "colle"}) }},
		{"polygon_article", func() (*Response, error) {
			return client.PolygonArticle(ctx, &PolygonArticleParams{Query: "https://www.polygon.com/dnd-forgotten-realms-guide-to-the-dalelands-ed-greenwood-review-interview/"})
		}},
		{"polygon_search", func() (*Response, error) { return client.PolygonSearch(ctx, &PolygonSearchParams{}) }},
		{"poshmark_product", func() (*Response, error) {
			return client.PoshmarkProduct(ctx, &PoshmarkProductParams{Query: "https://poshmark.com/listing/Nike-Football-Tshirt-6b1e751ace5b0aa5cc208c71"})
		}},
		{"poshmark_search", func() (*Response, error) { return client.PoshmarkSearch(ctx, &PoshmarkSearchParams{Query: "nike"}) }},
		{"prnewswire_article", func() (*Response, error) {
			return client.PrnewswireArticle(ctx, &PrnewswireArticleParams{Query: "test"})
		}},
		{"prnewswire_search", func() (*Response, error) {
			return client.PrnewswireSearch(ctx, &PrnewswireSearchParams{Query: "apple"})
		}},
		{"producthunt_product_info", func() (*Response, error) {
			return client.ProducthuntProductInfo(ctx, &ProducthuntProductInfoParams{Query: "https://www.producthunt.com/products/miro"})
		}},
		{"propublica_article", func() (*Response, error) {
			return client.PropublicaArticle(ctx, &PropublicaArticleParams{Query: "https://www.propublica.org/article/private-school-enrollment-contracts-expulsions"})
		}},
		{"propublica_search", func() (*Response, error) { return client.PropublicaSearch(ctx, &PropublicaSearchParams{}) }},
		{"proshop_product", func() (*Response, error) { return client.ProshopProduct(ctx, &ProshopProductParams{Query: "3071602"}) }},
		{"proshop_search", func() (*Response, error) { return client.ProshopSearch(ctx, &ProshopSearchParams{Query: "ssd"}) }},
		{"puma_product", func() (*Response, error) { return client.PumaProduct(ctx, &PumaProductParams{Query: "test"}) }},
		{"puma_search", func() (*Response, error) { return client.PumaSearch(ctx, &PumaSearchParams{Query: "test"}) }},
		{"quoka_ad", func() (*Response, error) {
			return client.QuokaAd(ctx, &QuokaAdParams{Query: "https://www.quoka.de/anzeigen/sport-wellness/sport-fitness/fahrraeder/mountain-bikes-bmx-raeder-rennraeder/anzeige/gravelbike-scott/49fh7h091d547i8317d7g11i3e702dd2.html"})
		}},
		{"quoka_search", func() (*Response, error) { return client.QuokaSearch(ctx, &QuokaSearchParams{Query: "fahrrad"}) }},
		{"rappi_product", func() (*Response, error) { return client.RappiProduct(ctx, &RappiProductParams{Query: "test"}) }},
		{"rappi_search", func() (*Response, error) { return client.RappiSearch(ctx, &RappiSearchParams{Query: "leche"}) }},
		{"ratemyprofessors_professor", func() (*Response, error) {
			return client.RatemyprofessorsProfessor(ctx, &RatemyprofessorsProfessorParams{Query: "1064107"})
		}},
		{"ratemyprofessors_search", func() (*Response, error) {
			return client.RatemyprofessorsSearch(ctx, &RatemyprofessorsSearchParams{Query: "smith"})
		}},
		{"realestatecomau_search", func() (*Response, error) {
			return client.RealestatecomauSearch(ctx, &RealestatecomauSearchParams{Query: "Sydney, NSW"})
		}},
		{"realtor_property", func() (*Response, error) {
			return client.RealtorProperty(ctx, &RealtorPropertyParams{Query: "https://www.realtor.com/realestateandhomes-detail/1492-E-57th-St_Brooklyn_NY_11234_M46117-61190"})
		}},
		{"realtor_search", func() (*Response, error) {
			return client.RealtorSearch(ctx, &RealtorSearchParams{Query: "https://www.realtor.com/realestateandhomes-search/New-York_NY"})
		}},
		{"redfin_property", func() (*Response, error) {
			return client.RedfinProperty(ctx, &RedfinPropertyParams{Query: "https://www.redfin.com/WA/Seattle/1120-8th-Ave-98101/unit-1603/home/14602?region_id=16163&region_type=6"})
		}},
		{"redfin_search", func() (*Response, error) {
			return client.RedfinSearch(ctx, &RedfinSearchParams{Query: "https://www.redfin.com/city/16163/WA/Seattle"})
		}},
		{"reichelt_product", func() (*Response, error) { return client.ReicheltProduct(ctx, &ReicheltProductParams{Query: "test"}) }},
		{"reichelt_search", func() (*Response, error) { return client.ReicheltSearch(ctx, &ReicheltSearchParams{Query: "test"}) }},
		{"reporterre_article", func() (*Response, error) {
			return client.ReporterreArticle(ctx, &ReporterreArticleParams{Query: "https://reporterre.net/Mais-que-veux-tu-planter-ici-apres-les-incendies-forestiers-et-habitants-debattent-de-l"})
		}},
		{"reporterre_search", func() (*Response, error) { return client.ReporterreSearch(ctx, &ReporterreSearchParams{}) }},
		{"repubblica_article", func() (*Response, error) {
			return client.RepubblicaArticle(ctx, &RepubblicaArticleParams{Query: "https://www.repubblica.it/sport/formulauno/2026/12/06/news/verstappen_vince_gp_abu_dhabi_f1-425776641/"})
		}},
		{"repubblica_search", func() (*Response, error) { return client.RepubblicaSearch(ctx, &RepubblicaSearchParams{}) }},
		{"responsiblestatecraft_article", func() (*Response, error) {
			return client.ResponsiblestatecraftArticle(ctx, &ResponsiblestatecraftArticleParams{Query: "https://responsiblestatecraft.org/2026-brics-summit/"})
		}},
		{"responsiblestatecraft_search", func() (*Response, error) {
			return client.ResponsiblestatecraftSearch(ctx, &ResponsiblestatecraftSearchParams{})
		}},
		{"restaurantdive_article", func() (*Response, error) {
			return client.RestaurantdiveArticle(ctx, &RestaurantdiveArticleParams{Query: "https://www.restaurantdive.com/news/value-wars-end-in-defeat-quality-competition/876304/"})
		}},
		{"restaurantdive_search", func() (*Response, error) { return client.RestaurantdiveSearch(ctx, &RestaurantdiveSearchParams{}) }},
		{"retaildive_article", func() (*Response, error) {
			return client.RetaildiveArticle(ctx, &RetaildiveArticleParams{Query: "https://www.retaildive.com/news/rhone-tom-ford-fashion-exec-first-president-apparel-retailers-tariff-woes/876375/"})
		}},
		{"retaildive_search", func() (*Response, error) { return client.RetaildiveSearch(ctx, &RetaildiveSearchParams{}) }},
		{"reuters_article", func() (*Response, error) {
			return client.ReutersArticle(ctx, &ReutersArticleParams{Query: "https://www.reuters.com/technology/metas-instagram-facebook-whatsapp-down-thousands-us-users-downdetector-shows-2026-12-14/"})
		}},
		{"reuters_search", func() (*Response, error) { return client.ReutersSearch(ctx, &ReutersSearchParams{Query: "instagram"}) }},
		{"reverb_product", func() (*Response, error) { return client.ReverbProduct(ctx, &ReverbProductParams{Query: "96933467"}) }},
		{"reverb_search", func() (*Response, error) { return client.ReverbSearch(ctx, &ReverbSearchParams{Query: "guitar"}) }},
		{"rexel_product", func() (*Response, error) {
			return client.RexelProduct(ctx, &RexelProductParams{Query: "https://www.rexel.fr/frx/HAGWXF122/p/71742449"})
		}},
		{"rexel_search", func() (*Response, error) { return client.RexelSearch(ctx, &RexelSearchParams{Query: "prise"}) }},
		{"rfi_article", func() (*Response, error) {
			return client.RfiArticle(ctx, &RfiArticleParams{Query: "https://www.rfi.fr/en/africa/20261206-mauritius-looks-to-migrants-to-fill-jobs-as-concerns-grow-over-workers-rights"})
		}},
		{"rfi_search", func() (*Response, error) { return client.RfiSearch(ctx, &RfiSearchParams{}) }},
		{"rightmove_property", func() (*Response, error) {
			return client.RightmoveProperty(ctx, &RightmovePropertyParams{Query: "https://www.rightmove.co.uk/properties/172438235"})
		}},
		{"rightmove_search", func() (*Response, error) {
			return client.RightmoveSearch(ctx, &RightmoveSearchParams{Query: "Bristol"})
		}},
		{"rockpapershotgun_article", func() (*Response, error) {
			return client.RockpapershotgunArticle(ctx, &RockpapershotgunArticleParams{Query: "https://www.rockpapershotgun.com/hollow-knight-silksong-walkthrough"})
		}},
		{"rockpapershotgun_search", func() (*Response, error) { return client.RockpapershotgunSearch(ctx, &RockpapershotgunSearchParams{}) }},
		{"royalcaribbean_search", func() (*Response, error) { return client.RoyalcaribbeanSearch(ctx, &RoyalcaribbeanSearchParams{}) }},
		{"rsonline_product", func() (*Response, error) {
			return client.RsonlineProduct(ctx, &RsonlineProductParams{Query: "https://uk.rs-online.com/web/p/splice-connectors/0303327"})
		}},
		{"rsonline_search", func() (*Response, error) {
			return client.RsonlineSearch(ctx, &RsonlineSearchParams{Query: "connector"})
		}},
		{"rtbf_article", func() (*Response, error) {
			return client.RtbfArticle(ctx, &RtbfArticleParams{Query: "https://www.rtbf.be/article/une-detenue-lourdement-condamnee-s-est-evadee-de-la-prison-de-haren-11826073"})
		}},
		{"rtbf_search", func() (*Response, error) { return client.RtbfSearch(ctx, &RtbfSearchParams{}) }},
		{"rts_article", func() (*Response, error) {
			return client.RtsArticle(ctx, &RtsArticleParams{Query: "https://www.rts.ch/info/suisse/2026/article/michael-graber-une-video-de-dispute-familiale-refait-surface-29438815.html"})
		}},
		{"rts_search", func() (*Response, error) { return client.RtsSearch(ctx, &RtsSearchParams{}) }},
		{"rusi_article", func() (*Response, error) {
			return client.RusiArticle(ctx, &RusiArticleParams{Query: "https://www.rusi.org/explore-our-research/publications/insights-papers/climate-security-risks-kenya-somalia-borderlands"})
		}},
		{"rusi_search", func() (*Response, error) { return client.RusiSearch(ctx, &RusiSearchParams{}) }},
		{"saashub_alternatives", func() (*Response, error) {
			return client.SaashubAlternatives(ctx, &SaashubAlternativesParams{Query: "https://saashub.com/notion-alternatives"})
		}},
		{"saashub_product", func() (*Response, error) {
			return client.SaashubProduct(ctx, &SaashubProductParams{Query: "https://saashub.com/notion"})
		}},
		{"saashub_search", func() (*Response, error) { return client.SaashubSearch(ctx, &SaashubSearchParams{Query: "notion"}) }},
		{"scmp_article", func() (*Response, error) {
			return client.ScmpArticle(ctx, &ScmpArticleParams{Query: "https://www.scmp.com/news/china/military/article/3377027/chinas-upgraded-df-17-missiles-could-reduce-us-bases-japan-ashes-report-says"})
		}},
		{"scmp_search", func() (*Response, error) { return client.ScmpSearch(ctx, &ScmpSearchParams{}) }},
		{"scotusblog_article", func() (*Response, error) {
			return client.ScotusblogArticle(ctx, &ScotusblogArticleParams{Query: "https://www.scotusblog.com/2026/12/live-blog-on-major-second-amendment-case-for-wednesday-december-2/"})
		}},
		{"scotusblog_search", func() (*Response, error) { return client.ScotusblogSearch(ctx, &ScotusblogSearchParams{}) }},
		{"securityweek_article", func() (*Response, error) {
			return client.SecurityweekArticle(ctx, &SecurityweekArticleParams{Query: "https://www.securityweek.com/microsoft-warns-of-exploited-exchange-zero-day/"})
		}},
		{"securityweek_search", func() (*Response, error) { return client.SecurityweekSearch(ctx, &SecurityweekSearchParams{}) }},
		{"seek_job", func() (*Response, error) { return client.SeekJob(ctx, &SeekJobParams{Query: "test"}) }},
		{"seek_search", func() (*Response, error) { return client.SeekSearch(ctx, &SeekSearchParams{Query: "nurse"}) }},
		{"seekingalpha_article", func() (*Response, error) {
			return client.SeekingalphaArticle(ctx, &SeekingalphaArticleParams{Query: "https://seekingalpha.com/news/4679793-howard-marks-buffett-s-lasting-lesson-for-investors-is-the-discipline-to-wait"})
		}},
		{"seekingalpha_search", func() (*Response, error) { return client.SeekingalphaSearch(ctx, &SeekingalphaSearchParams{}) }},
		{"seloger_agency", func() (*Response, error) {
			return client.SelogerAgency(ctx, &SelogerAgencyParams{Query: "M4CABaoTPq6s1B6LAoxZ5n"})
		}},
		{"seloger_agency_rent", func() (*Response, error) {
			return client.SelogerAgencyRent(ctx, &SelogerAgencyRentParams{Query: "7RznN5meLVFjnybjBiLYAD"})
		}},
		{"seloger_agency_sale", func() (*Response, error) {
			return client.SelogerAgencySale(ctx, &SelogerAgencySaleParams{Query: "7RznN5meLVFjnybjBiLYAD"})
		}},
		{"seloger_property", func() (*Response, error) {
			return client.SelogerProperty(ctx, &SelogerPropertyParams{Query: "https://www.seloger.com/annonce/achat/nouvelle-aquitaine/gironde-33/bordeaux-33000/26681SW32D46"})
		}},
		{"seloger_search", func() (*Response, error) {
			return client.SelogerSearch(ctx, &SelogerSearchParams{Query: "https://www.seloger.com/classified-search?distributionTypes=Buy&estateTypes=House,Apartment&locations=AD08FR13100"})
		}},
		{"sephora_product", func() (*Response, error) {
			return client.SephoraProduct(ctx, &SephoraProductParams{Query: "https://www.sephora.fr/p/midnight-espresso---eau-de-parfum-au-cafe-831955.html"})
		}},
		{"sephora_search", func() (*Response, error) { return client.SephoraSearch(ctx, &SephoraSearchParams{Query: "mascara"}) }},
		{"shein_product", func() (*Response, error) {
			return client.SheinProduct(ctx, &SheinProductParams{Query: "https://us.shein.com/Aloruh-Women-s-Elegant-Halter-Neck-Tie-Mini-Dress-p-564689578.html"})
		}},
		{"shein_search", func() (*Response, error) { return client.SheinSearch(ctx, &SheinSearchParams{Query: "dress"}) }},
		{"shophouzz_product", func() (*Response, error) {
			return client.ShophouzzProduct(ctx, &ShophouzzProductParams{Query: "https://shophouzz.com/products/burke-counter-stool-cognac-vegan-leather-white-oak-veneer-metal-dowel-prvw-vr-186041078"})
		}},
		{"shopify_apps", func() (*Response, error) {
			return client.ShopifyApps(ctx, &ShopifyAppsParams{Query: "https://apps.shopify.com/judgeme"})
		}},
		{"shopify_catalog", func() (*Response, error) {
			return client.ShopifyCatalog(ctx, &ShopifyCatalogParams{Query: "https://www.decathlon.com"})
		}},
		{"shopify_collections", func() (*Response, error) {
			return client.ShopifyCollections(ctx, &ShopifyCollectionsParams{Query: "https://www.decathlon.com"})
		}},
		{"shopify_product", func() (*Response, error) {
			return client.ShopifyProduct(ctx, &ShopifyProductParams{Query: "https://www.decathlon.com/products/simond-backpacking-sleeping-bag-mt500-41-f-synthetic-346446"})
		}},
		{"si_article", func() (*Response, error) {
			return client.SiArticle(ctx, &SiArticleParams{Query: "https://www.si.com/college-football/2026-cfp-expert-predictions-every-matchup-in-bracket"})
		}},
		{"si_search", func() (*Response, error) { return client.SiSearch(ctx, &SiSearchParams{}) }},
		{"similarweb_domain", func() (*Response, error) {
			return client.SimilarwebDomain(ctx, &SimilarwebDomainParams{Query: "google.com"})
		}},
		{"similarweb_search", func() (*Response, error) {
			return client.SimilarwebSearch(ctx, &SimilarwebSearchParams{Query: "google.com"})
		}},
		{"skruvat_product", func() (*Response, error) {
			return client.SkruvatProduct(ctx, &SkruvatProductParams{Query: "https://www.skruvat.se/reservdelar/filter-service/oljefilter/oljefilter-p1183559"})
		}},
		{"skruvat_search", func() (*Response, error) { return client.SkruvatSearch(ctx, &SkruvatSearchParams{Query: "oljefilter"}) }},
		{"slate_article", func() (*Response, error) {
			return client.SlateArticle(ctx, &SlateArticleParams{Query: "https://slate.com/life/2026/12/sex-gay-male-husband-grindr-bdsm-dom-sub.html"})
		}},
		{"slate_search", func() (*Response, error) { return client.SlateSearch(ctx, &SlateSearchParams{}) }},
		{"smh_article", func() (*Response, error) {
			return client.SmhArticle(ctx, &SmhArticleParams{Query: "https://www.smh.com.au/politics/federal/rabbi-says-bondi-hanukkah-event-has-global-significance-as-crowds-gather-20261206-p61k65.html"})
		}},
		{"smh_search", func() (*Response, error) { return client.SmhSearch(ctx, &SmhSearchParams{}) }},
		{"snapeda_product", func() (*Response, error) {
			return client.SnapedaProduct(ctx, &SnapedaProductParams{Query: "CYPD3175-24LQXQ/Cypress Semiconductor"})
		}},
		{"snapeda_search", func() (*Response, error) { return client.SnapedaSearch(ctx, &SnapedaSearchParams{Query: "USB Type C"}) }},
		{"spiegel_article", func() (*Response, error) {
			return client.SpiegelArticle(ctx, &SpiegelArticleParams{Query: "https://www.spiegel.de/ausland/polen-drei-jahrzehnte-dauerboom-frueher-osten-heute-westen-a-704b1cd4-fa78-40e1-bab5-e1d8acd855c7"})
		}},
		{"spiegel_search", func() (*Response, error) { return client.SpiegelSearch(ctx, &SpiegelSearchParams{}) }},
		{"stadiumgoods_product", func() (*Response, error) {
			return client.StadiumgoodsProduct(ctx, &StadiumgoodsProductParams{Query: "test"})
		}},
		{"starbucks_menu", func() (*Response, error) { return client.StarbucksMenu(ctx, &StarbucksMenuParams{}) }},
		{"starbucks_product", func() (*Response, error) {
			return client.StarbucksProduct(ctx, &StarbucksProductParams{Query: "418/hot"})
		}},
		{"starbucks_search", func() (*Response, error) { return client.StarbucksSearch(ctx, &StarbucksSearchParams{}) }},
		{"statnews_article", func() (*Response, error) {
			return client.StatnewsArticle(ctx, &StatnewsArticleParams{Query: "https://www.statnews.com/2026/12/04/school-vaccine-exemptions-supreme-court-rejects-vaccine-mandate-challenge/"})
		}},
		{"statnews_search", func() (*Response, error) { return client.StatnewsSearch(ctx, &StatnewsSearchParams{}) }},
		{"stats", func() (*Response, error) { return client.Stats(ctx, &StatsParams{}) }},
		{"steam_product", func() (*Response, error) { return client.SteamProduct(ctx, &SteamProductParams{Query: "test"}) }},
		{"steam_search", func() (*Response, error) { return client.SteamSearch(ctx, &SteamSearchParams{Query: "test"}) }},
		{"stockx_product", func() (*Response, error) {
			return client.StockxProduct(ctx, &StockxProductParams{Query: "nike-air-max-1-travis-scott-wheat"})
		}},
		{"stockx_search", func() (*Response, error) {
			return client.StockxSearch(ctx, &StockxSearchParams{Query: "Air Jordan Retro"})
		}},
		{"stockx_trends", func() (*Response, error) { return client.StockxTrends(ctx, &StockxTrendsParams{Query: "sneakers"}) }},
		{"straitstimes_article", func() (*Response, error) {
			return client.StraitstimesArticle(ctx, &StraitstimesArticleParams{Query: "https://www.straitstimes.com/singapore/singapore-and-oman-upgrade-mutual-diplomatic-representation"})
		}},
		{"straitstimes_search", func() (*Response, error) { return client.StraitstimesSearch(ctx, &StraitstimesSearchParams{}) }},
		{"stubhub_event", func() (*Response, error) { return client.StubhubEvent(ctx, &StubhubEventParams{Query: "test"}) }},
		{"stubhub_search", func() (*Response, error) { return client.StubhubSearch(ctx, &StubhubSearchParams{Query: "nba"}) }},
		{"subito_ad", func() (*Response, error) {
			return client.SubitoAd(ctx, &SubitoAdParams{Query: "https://www.subito.it/telefonia/iphone-6s-trento-671714560.htm"})
		}},
		{"subito_search", func() (*Response, error) { return client.SubitoSearch(ctx, &SubitoSearchParams{Query: "iphone"}) }},
		{"supplychaindive_article", func() (*Response, error) {
			return client.SupplychaindiveArticle(ctx, &SupplychaindiveArticleParams{Query: "https://www.supplychaindive.com/news/shippers-aim-to-scale-transport-provider-networks-in-2027/876180/"})
		}},
		{"supplychaindive_search", func() (*Response, error) { return client.SupplychaindiveSearch(ctx, &SupplychaindiveSearchParams{}) }},
		{"taaft_search", func() (*Response, error) { return client.TaaftSearch(ctx, &TaaftSearchParams{Query: "writing"}) }},
		{"taaft_tool", func() (*Response, error) {
			return client.TaaftTool(ctx, &TaaftToolParams{Query: "https://theresanaiforthat.com/ai/chatgpt/"})
		}},
		{"target_product", func() (*Response, error) { return client.TargetProduct(ctx, &TargetProductParams{Query: "17457624"}) }},
		{"target_search", func() (*Response, error) { return client.TargetSearch(ctx, &TargetSearchParams{Query: "shampoo"}) }},
		{"tdlr_license", func() (*Response, error) { return client.TdlrLicense(ctx, &TdlrLicenseParams{Query: "test"}) }},
		{"tdlr_search", func() (*Response, error) { return client.TdlrSearch(ctx, &TdlrSearchParams{}) }},
		{"techcrunch_article", func() (*Response, error) {
			return client.TechcrunchArticle(ctx, &TechcrunchArticleParams{Query: "https://techcrunch.com/2026/12/05/openai-and-anthropic-say-newfound-cryptography-vulnerabilities-arent-an-immediate-threat/"})
		}},
		{"techcrunch_search", func() (*Response, error) { return client.TechcrunchSearch(ctx, &TechcrunchSearchParams{}) }},
		{"ted_notice", func() (*Response, error) { return client.TedNotice(ctx, &TedNoticeParams{Query: "30-2026"}) }},
		{"ted_search", func() (*Response, error) { return client.TedSearch(ctx, &TedSearchParams{}) }},
		{"thalia_product", func() (*Response, error) {
			return client.ThaliaProduct(ctx, &ThaliaProductParams{Query: "A1074644377"})
		}},
		{"thalia_search", func() (*Response, error) { return client.ThaliaSearch(ctx, &ThaliaSearchParams{Query: "Harry Potter"}) }},
		{"thansen_product", func() (*Response, error) {
			return client.ThansenProduct(ctx, &ThansenProductParams{Query: "https://www.thansen.dk/bil/reservedele/oliefilter/oliefilter/n-241938308/pn-241184421"})
		}},
		{"thansen_search", func() (*Response, error) { return client.ThansenSearch(ctx, &ThansenSearchParams{Query: "oliefilter"}) }},
		{"theconversation_article", func() (*Response, error) {
			return client.TheconversationArticle(ctx, &TheconversationArticleParams{Query: "https://theconversation.com/augmenter-le-nombre-de-satellites-en-orbite-suffit-il-a-ameliorer-nos-connexions-295991"})
		}},
		{"theconversation_search", func() (*Response, error) { return client.TheconversationSearch(ctx, &TheconversationSearchParams{}) }},
		{"thediplomat_article", func() (*Response, error) {
			return client.ThediplomatArticle(ctx, &ThediplomatArticleParams{Query: "https://thediplomat.com/2026/12/what-australians-think-about-china-and-the-us/"})
		}},
		{"thediplomat_search", func() (*Response, error) { return client.ThediplomatSearch(ctx, &ThediplomatSearchParams{}) }},
		{"thefork_restaurant", func() (*Response, error) {
			return client.TheforkRestaurant(ctx, &TheforkRestaurantParams{Query: "https://www.thefork.fr/restaurant/salamboo-amilkar-r10892#date=2026-12-15&rankedBy=SEARCH_ENGINE"})
		}},
		{"thefork_search", func() (*Response, error) {
			return client.TheforkSearch(ctx, &TheforkSearchParams{Query: "https://www.thefork.fr/search?cityId=529135&date=2026-12-15&hour=660&partySize=8&timezone=Europe%2FParis"})
		}},
		{"theguardian_article", func() (*Response, error) {
			return client.TheguardianArticle(ctx, &TheguardianArticleParams{Query: "https://www.theguardian.com/world/2026/dec/05/russian-drones-target-people-gathering-round-christmas-tree-in-zaporizhzhia"})
		}},
		{"theguardian_search", func() (*Response, error) { return client.TheguardianSearch(ctx, &TheguardianSearchParams{}) }},
		{"thehackernews_article", func() (*Response, error) {
			return client.ThehackernewsArticle(ctx, &ThehackernewsArticleParams{Query: "https://thehackernews.com/2026/12/patchwork-hackers-target-123.html"})
		}},
		{"thehackernews_search", func() (*Response, error) { return client.ThehackernewsSearch(ctx, &ThehackernewsSearchParams{}) }},
		{"thehill_article", func() (*Response, error) {
			return client.ThehillArticle(ctx, &ThehillArticleParams{Query: "https://thehill.com/homenews/administration/6260680-rubio-quietly-aligns-with-china-hawks-as-nvidia-scandal-splits-trump-world/"})
		}},
		{"thehill_search", func() (*Response, error) { return client.ThehillSearch(ctx, &ThehillSearchParams{}) }},
		{"thehindu_article", func() (*Response, error) {
			return client.ThehinduArticle(ctx, &ThehinduArticleParams{Query: "https://www.thehindu.com/infographics/2026-12-03/disability-questions-in-indian-census-history-rpwd-act/index.html"})
		}},
		{"thehindu_search", func() (*Response, error) { return client.ThehinduSearch(ctx, &ThehinduSearchParams{}) }},
		{"theintercept_article", func() (*Response, error) {
			return client.TheinterceptArticle(ctx, &TheinterceptArticleParams{Query: "https://theintercept.com/2026/12/06/secret-grand-jury-fergie-chambers-gaza/"})
		}},
		{"theintercept_search", func() (*Response, error) { return client.TheinterceptSearch(ctx, &TheinterceptSearchParams{}) }},
		{"therealdeal_article", func() (*Response, error) {
			return client.TherealdealArticle(ctx, &TherealdealArticleParams{Query: "https://therealdeal.com/national/2026/12/05/housing-notes-your-mortgage-rate-has-a-hyperscaler-problem/"})
		}},
		{"therealdeal_search", func() (*Response, error) { return client.TherealdealSearch(ctx, &TherealdealSearchParams{}) }},
		{"therecord_article", func() (*Response, error) {
			return client.TherecordArticle(ctx, &TherecordArticleParams{Query: "https://therecord.media/news/influence-operations"})
		}},
		{"therecord_search", func() (*Response, error) { return client.TherecordSearch(ctx, &TherecordSearchParams{}) }},
		{"theverge_article", func() (*Response, error) {
			return client.ThevergeArticle(ctx, &ThevergeArticleParams{Query: "https://www.theverge.com/tech/1050996/framework-laptop-12-fedora-linux-intel-wildcat-lake-8gb-review"})
		}},
		{"theverge_search", func() (*Response, error) { return client.ThevergeSearch(ctx, &ThevergeSearchParams{}) }},
		{"thomasnet_company", func() (*Response, error) {
			return client.ThomasnetCompany(ctx, &ThomasnetCompanyParams{Query: "https://www.thomasnet.com/company/zepole-supply-co-20088400/profile"})
		}},
		{"thomasnet_search", func() (*Response, error) {
			return client.ThomasnetSearch(ctx, &ThomasnetSearchParams{Query: "https://www.thomasnet.com/suppliers/search?searchterm=Table+Forks"})
		}},
		{"ticketmaster_event", func() (*Response, error) {
			return client.TicketmasterEvent(ctx, &TicketmasterEventParams{Query: "test"})
		}},
		{"ticketmaster_search", func() (*Response, error) {
			return client.TicketmasterSearch(ctx, &TicketmasterSearchParams{Query: "jazz"})
		}},
		{"tiktok_post_info", func() (*Response, error) {
			return client.TiktokPostInfo(ctx, &TiktokPostInfoParams{Query: "https://www.tiktok.com/@oddanimalspecimens/video/7198206283571285294"})
		}},
		{"tiktok_user_info", func() (*Response, error) {
			return client.TiktokUserInfo(ctx, &TiktokUserInfoParams{Query: "oddanimalspecimens"})
		}},
		{"tiktoktopads_ad", func() (*Response, error) {
			return client.TiktoktopadsAd(ctx, &TiktoktopadsAdParams{Query: "https://ads.tiktok.com/business/creativecenter/topads/7686267188656750612/pc/en?period=30"})
		}},
		{"tiktoktopads_search", func() (*Response, error) { return client.TiktoktopadsSearch(ctx, &TiktoktopadsSearchParams{}) }},
		{"time_article", func() (*Response, error) {
			return client.TimeArticle(ctx, &TimeArticleParams{Query: "https://time.com/article/2026/12/06/chuck-schumer-to-retire-in-2028-after-nearly-five-decades-in-congress/"})
		}},
		{"time_search", func() (*Response, error) { return client.TimeSearch(ctx, &TimeSearchParams{}) }},
		{"timesofindia_article", func() (*Response, error) {
			return client.TimesofindiaArticle(ctx, &TimesofindiaArticleParams{Query: "https://timesofindia.indiatimes.com"})
		}},
		{"timesofindia_search", func() (*Response, error) { return client.TimesofindiaSearch(ctx, &TimesofindiaSearchParams{}) }},
		{"tinylaunch_product", func() (*Response, error) {
			return client.TinylaunchProduct(ctx, &TinylaunchProductParams{Query: "35667-demoly"})
		}},
		{"tinylaunch_search", func() (*Response, error) {
			return client.TinylaunchSearch(ctx, &TinylaunchSearchParams{Query: "https://tinylaunch.com/"})
		}},
		{"tori_ad", func() (*Response, error) {
			return client.ToriAd(ctx, &ToriAdParams{Query: "https://www.tori.fi/recommerce/forsale/item/48144933"})
		}},
		{"tori_search", func() (*Response, error) { return client.ToriSearch(ctx, &ToriSearchParams{Query: "pyora"}) }},
		{"tradeaplane_listing", func() (*Response, error) {
			return client.TradeaplaneListing(ctx, &TradeaplaneListingParams{Query: "https://www.trade-a-plane.com/search?category_level1=Piston+Engine&make=ROLLS+ROYCE&model=PACKARD+V-1650&listing_id=2419556&s-type=engine"})
		}},
		{"tradeaplane_search", func() (*Response, error) {
			return client.TradeaplaneSearch(ctx, &TradeaplaneSearchParams{Query: "rol"})
		}},
		{"tradera_ad", func() (*Response, error) {
			return client.TraderaAd(ctx, &TraderaAdParams{Query: "https://www.tradera.com/item/340775/763632389/fonsterlampa-taklampa-med-dekorativ-led-lampa-och-massingsfargad-sockel"})
		}},
		{"tradera_search", func() (*Response, error) { return client.TraderaSearch(ctx, &TraderaSearchParams{Query: "lampa"}) }},
		{"trustpilot_company_info", func() (*Response, error) {
			return client.TrustpilotCompanyInfo(ctx, &TrustpilotCompanyInfoParams{Query: "https://www.trustpilot.com/review/nordvpn.com"})
		}},
		{"tutti_ad", func() (*Response, error) {
			return client.TuttiAd(ctx, &TuttiAdParams{Query: "https://www.tutti.ch/de/vi/84727304"})
		}},
		{"tutti_search", func() (*Response, error) {
			return client.TuttiSearch(ctx, &TuttiSearchParams{Query: "https://www.tutti.ch/de/q/e-bike-velos/Ak6ZFLUJpa2WoYmljeWNsZXOUwMDAwA"})
		}},
		{"tweedehands_ad", func() (*Response, error) {
			return client.TweedehandsAd(ctx, &TweedehandsAdParams{Query: "https://www.2dehands.be/v/fietsen-en-brommers/fietsen-heren-herenfietsen/a168270333-mechanische-fiets-stevens-esprit-56"})
		}},
		{"tweedehands_search", func() (*Response, error) {
			return client.TweedehandsSearch(ctx, &TweedehandsSearchParams{Query: "fiets"})
		}},
		{"uneed_alternatives", func() (*Response, error) {
			return client.UneedAlternatives(ctx, &UneedAlternativesParams{Query: "https://www.uneed.best/alternatives/product-hunt"})
		}},
		{"uneed_product", func() (*Response, error) {
			return client.UneedProduct(ctx, &UneedProductParams{Query: "https://www.uneed.best/tool/clipory"})
		}},
		{"uneed_search", func() (*Response, error) {
			return client.UneedSearch(ctx, &UneedSearchParams{Query: "https://www.uneed.best/"})
		}},
		{"uniqlo_product", func() (*Response, error) { return client.UniqloProduct(ctx, &UniqloProductParams{Query: "test"}) }},
		{"untappd_beer", func() (*Response, error) { return client.UntappdBeer(ctx, &UntappdBeerParams{Query: "4509"}) }},
		{"untappd_search", func() (*Response, error) { return client.UntappdSearch(ctx, &UntappdSearchParams{Query: "ipa"}) }},
		{"upwork_freelancer", func() (*Response, error) {
			return client.UpworkFreelancer(ctx, &UpworkFreelancerParams{Query: "~0123456789abcdef01"})
		}},
		{"upwork_jobs", func() (*Response, error) { return client.UpworkJobs(ctx, &UpworkJobsParams{Query: "api-development"}) }},
		{"upwork_services", func() (*Response, error) {
			return client.UpworkServices(ctx, &UpworkServicesParams{Query: "mobile-apps"})
		}},
		{"upwork_services_info", func() (*Response, error) {
			return client.UpworkServicesInfo(ctx, &UpworkServicesInfoParams{Query: "https://www.upwork.com/services/product/development-it-mobile-app-developer-android-ios-flutter-application-hybrid-apps-1403673770703212544"})
		}},
		{"usage", func() (*Response, error) { return client.Usage(ctx) }},
		{"usaspending_award", func() (*Response, error) {
			return client.UsaspendingAward(ctx, &UsaspendingAwardParams{Query: "CONT_AWD_GSFC0198106DNAS526555_8000_-NONE-_-NONE-."})
		}},
		{"usaspending_search", func() (*Response, error) {
			return client.UsaspendingSearch(ctx, &UsaspendingSearchParams{Query: "software. An award URL returns 400."})
		}},
		{"usatoday_article", func() (*Response, error) {
			return client.UsatodayArticle(ctx, &UsatodayArticleParams{Query: "https://www.usatoday.com/story/news/nation/2026/12/06/nolan-wells-death-investigation-update/92940218007/"})
		}},
		{"usatoday_search", func() (*Response, error) { return client.UsatodaySearch(ctx, &UsatodaySearchParams{}) }},
		{"utilitydive_article", func() (*Response, error) {
			return client.UtilitydiveArticle(ctx, &UtilitydiveArticleParams{Query: "https://www.utilitydive.com/news/2026-q3-roundup-utilities-seek-to-reassure-investors-amid-election-fallout/875726/"})
		}},
		{"utilitydive_search", func() (*Response, error) { return client.UtilitydiveSearch(ctx, &UtilitydiveSearchParams{}) }},
		{"v_20minutes_article", func() (*Response, error) {
			return client.V20minutesArticle(ctx, &V20minutesArticleParams{Query: "https://programme-tv.20minutes.fr/programmes/2026-12-06-france-5-1786065380/"})
		}},
		{"v_20minutes_search", func() (*Response, error) { return client.V20minutesSearch(ctx, &V20minutesSearchParams{}) }},
		{"variety_article", func() (*Response, error) {
			return client.VarietyArticle(ctx, &VarietyArticleParams{Query: "https://variety.com/2026/tv/news/snl-amanda-seyfried-mean-girls-elizabeth-holmes-mamma-mia-1236966990/"})
		}},
		{"variety_search", func() (*Response, error) { return client.VarietySearch(ctx, &VarietySearchParams{}) }},
		{"verkkokauppa_product", func() (*Response, error) {
			return client.VerkkokauppaProduct(ctx, &VerkkokauppaProductParams{Query: "https://www.verkkokauppa.com/fi/product/986497/Sony-WH-1000XM6-vastamelukuulokkeet-musta"})
		}},
		{"verkkokauppa_search", func() (*Response, error) {
			return client.VerkkokauppaSearch(ctx, &VerkkokauppaSearchParams{Query: "sony"})
		}},
		{"vestiairecollective_product", func() (*Response, error) {
			return client.VestiairecollectiveProduct(ctx, &VestiairecollectiveProductParams{Query: "https://www.vestiairecollective.com/vetements-femme/vestes/chanel/vesteblouson-chanel-la-petite-veste-noire-en-tweed-rose-73024488.shtml"})
		}},
		{"vestiairecollective_search", func() (*Response, error) {
			return client.VestiairecollectiveSearch(ctx, &VestiairecollectiveSearchParams{Query: "chanel"})
		}},
		{"vg247_article", func() (*Response, error) {
			return client.Vg247Article(ctx, &Vg247ArticleParams{Query: "https://www.vg247.com/ea-sports-fc-26-wonderkids-best-young-players"})
		}},
		{"vg247_search", func() (*Response, error) { return client.Vg247Search(ctx, &Vg247SearchParams{}) }},
		{"vikingcruises_search", func() (*Response, error) {
			return client.VikingcruisesSearch(ctx, &VikingcruisesSearchParams{Query: "Europe"})
		}},
		{"vinted_item", func() (*Response, error) {
			return client.VintedItem(ctx, &VintedItemParams{Query: "https://www.vinted.com/items/9437210920-purple-prom-dress"})
		}},
		{"vinted_search", func() (*Response, error) { return client.VintedSearch(ctx, &VintedSearchParams{Query: "nike"}) }},
		{"vinted_user_info", func() (*Response, error) {
			return client.VintedUserInfo(ctx, &VintedUserInfoParams{Query: "https://www.vinted.fr/member/123456789-username"})
		}},
		{"virginvoyages_sailing", func() (*Response, error) {
			return client.VirginvoyagesSailing(ctx, &VirginvoyagesSailingParams{Query: "4NKW"})
		}},
		{"virginvoyages_search", func() (*Response, error) { return client.VirginvoyagesSearch(ctx, &VirginvoyagesSearchParams{}) }},
		{"vivanuncios_ad", func() (*Response, error) {
			return client.VivanunciosAd(ctx, &VivanunciosAdParams{Query: "https://www.vivanuncios.com.mx/a-venta-casa-en-condominio/condominio-fuentes-del-lago/casa-en-condominio-en-condominio-fuentes-del-lago/151361871"})
		}},
		{"vivanuncios_search", func() (*Response, error) {
			return client.VivanunciosSearch(ctx, &VivanunciosSearchParams{Query: "https://www.vivanuncios.com.mx/s-venta-inmuebles/aguascalientes/v1c1097l1000p1"})
		}},
		{"vivareal_property", func() (*Response, error) {
			return client.VivarealProperty(ctx, &VivarealPropertyParams{Query: "https://www.vivareal.com.br/imovel/apartamento-3-quartos-brooklin-zona-sul-sao-paulo-com-garagem-186m2-venda-RS3710000-id-2776423622/"})
		}},
		{"vivareal_search", func() (*Response, error) {
			return client.VivarealSearch(ctx, &VivarealSearchParams{Query: "São Paulo"})
		}},
		{"vox_article", func() (*Response, error) {
			return client.VoxArticle(ctx, &VoxArticleParams{Query: "https://www.vox.com/future-perfect/512970/ai-recursive-self-improvement-extinction"})
		}},
		{"vox_search", func() (*Response, error) { return client.VoxSearch(ctx, &VoxSearchParams{}) }},
		{"wallapop_ad", func() (*Response, error) {
			return client.WallapopAd(ctx, &WallapopAdParams{Query: "https://es.wallapop.com/item/apple-iphone-16-pro-256gb-titanio-natural-6-3-ios-1329582820"})
		}},
		{"wallapop_search", func() (*Response, error) { return client.WallapopSearch(ctx, &WallapopSearchParams{Query: "iphone"}) }},
		{"walmart_product", func() (*Response, error) {
			return client.WalmartProduct(ctx, &WalmartProductParams{Query: "138762768"})
		}},
		{"walmart_reviews", func() (*Response, error) {
			return client.WalmartReviews(ctx, &WalmartReviewsParams{Query: "138762768"})
		}},
		{"walmart_search", func() (*Response, error) { return client.WalmartSearch(ctx, &WalmartSearchParams{Query: "bread"}) }},
		{"walmart_seller", func() (*Response, error) { return client.WalmartSeller(ctx, &WalmartSellerParams{Query: "11271"}) }},
		{"walmart_suggest", func() (*Response, error) { return client.WalmartSuggest(ctx, &WalmartSuggestParams{Query: "apples"}) }},
		{"warontherocks_article", func() (*Response, error) {
			return client.WarontherocksArticle(ctx, &WarontherocksArticleParams{Query: "https://warontherocks.com/the-missing-evidence-behind-hegseths-war-college-reforms/"})
		}},
		{"warontherocks_search", func() (*Response, error) { return client.WarontherocksSearch(ctx, &WarontherocksSearchParams{}) }},
		{"washingtonpost_article", func() (*Response, error) {
			return client.WashingtonpostArticle(ctx, &WashingtonpostArticleParams{Query: "https://www.washingtonpost.com/politics/2026/12/06/schumer-says-he-will-not-seek-re-election-2028/"})
		}},
		{"washingtonpost_search", func() (*Response, error) { return client.WashingtonpostSearch(ctx, &WashingtonpostSearchParams{}) }},
		{"website_antibot", func() (*Response, error) {
			return client.WebsiteAntibot(ctx, &WebsiteAntibotParams{Query: "https://www.example.com"})
		}},
		{"website_crawler", func() (*Response, error) {
			return client.WebsiteCrawler(ctx, &WebsiteCrawlerParams{Query: "https://example.com"})
		}},
		{"website_email_phone_extractor", func() (*Response, error) {
			return client.WebsiteEmailPhoneExtractor(ctx, &WebsiteEmailPhoneExtractorParams{Query: "https://www.hexa.cc"})
		}},
		{"website_rendering", func() (*Response, error) {
			return client.WebsiteRendering(ctx, &WebsiteRenderingParams{Query: "https://example.com"})
		}},
		{"website_screenshot", func() (*Response, error) {
			return client.WebsiteScreenshot(ctx, &WebsiteScreenshotParams{URL: "https://www.amazon.com/s?k=pokemon"})
		}},
		{"website_technology", func() (*Response, error) {
			return client.WebsiteTechnology(ctx, &WebsiteTechnologyParams{Query: "https://example.com"})
		}},
		{"website_webunlocker", func() (*Response, error) {
			return client.WebsiteWebunlocker(ctx, &WebsiteWebunlockerParams{Query: "https://www.norauto.fr/t/pneu/w-185-h-55-r-14/ete-s/80-l-h-q.html"})
		}},
		{"weibo_post_info", func() (*Response, error) { return client.WeiboPostInfo(ctx, &WeiboPostInfoParams{Query: "test"}) }},
		{"weibo_search", func() (*Response, error) { return client.WeiboSearch(ctx, &WeiboSearchParams{Query: "test"}) }},
		{"welcometothejungle_company", func() (*Response, error) {
			return client.WelcometothejungleCompany(ctx, &WelcometothejungleCompanyParams{Query: "alan"})
		}},
		{"welcometothejungle_search", func() (*Response, error) {
			return client.WelcometothejungleSearch(ctx, &WelcometothejungleSearchParams{Query: "python"})
		}},
		{"wellfound_company_info", func() (*Response, error) {
			return client.WellfoundCompanyInfo(ctx, &WellfoundCompanyInfoParams{Query: "https://wellfound.com/company/dataiku"})
		}},
		{"whatnot_product", func() (*Response, error) {
			return client.WhatnotProduct(ctx, &WhatnotProductParams{Query: "https://www.whatnot.com/listing/TGlzdGluZ05vZGU6MjcxNjExNzgxMQ=="})
		}},
		{"whatnot_search", func() (*Response, error) { return client.WhatnotSearch(ctx, &WhatnotSearchParams{Query: "pokemon"}) }},
		{"willhaben_ad", func() (*Response, error) {
			return client.WillhabenAd(ctx, &WillhabenAdParams{Query: "https://www.willhaben.at/iad/kaufen-und-verkaufen/d/fahrrad-28zoll-fahrrad-city-bike-950021218/"})
		}},
		{"willhaben_search", func() (*Response, error) {
			return client.WillhabenSearch(ctx, &WillhabenSearchParams{Query: "fahrrad"})
		}},
		{"worten_product", func() (*Response, error) {
			return client.WortenProduct(ctx, &WortenProductParams{Query: "https://www.worten.pt/produtos/protetor-solar-rosto-antimanchas-com-cor-solare-mrkean-5600954015041"})
		}},
		{"worten_search", func() (*Response, error) {
			return client.WortenSearch(ctx, &WortenSearchParams{Query: "protetor solar rosto"})
		}},
		{"x_post_info", func() (*Response, error) {
			return client.XPostInfo(ctx, &XPostInfoParams{Query: "https://x.com/example-user/status/0000000000000000001"})
		}},
		{"x_profile_info", func() (*Response, error) { return client.XProfileInfo(ctx, &XProfileInfoParams{Query: "elonmusk"}) }},
		{"yahoo_search", func() (*Response, error) { return client.YahooSearch(ctx, &YahooSearchParams{Query: "test"}) }},
		{"yahoofinance_article", func() (*Response, error) {
			return client.YahoofinanceArticle(ctx, &YahoofinanceArticleParams{Query: "https://finance.yahoo.com/technology/article/cyberattacks-and-outages-here-are-all-of-the-major-national-disruptions-in-november-181143019.html"})
		}},
		{"yahoofinance_search", func() (*Response, error) { return client.YahoofinanceSearch(ctx, &YahoofinanceSearchParams{}) }},
		{"yahoosports_article", func() (*Response, error) {
			return client.YahoosportsArticle(ctx, &YahoosportsArticleParams{Query: "https://sports.yahoo.com/mlb/article/dusty-baker-bruce-bochy-elected-to-baseball-hall-of-fame-by-contemporary-era-committee-012742945.html"})
		}},
		{"yahoosports_search", func() (*Response, error) { return client.YahoosportsSearch(ctx, &YahoosportsSearchParams{}) }},
		{"yellowpages_business", func() (*Response, error) {
			return client.YellowpagesBusiness(ctx, &YellowpagesBusinessParams{Query: "https://www.yellowpages.com/los-angeles-ca/mip/anawalt-lumber-13945594?lid=1002108313121"})
		}},
		{"yellowpages_search", func() (*Response, error) {
			return client.YellowpagesSearch(ctx, &YellowpagesSearchParams{Query: "https://www.yellowpages.com/los-angeles-ca/plumbers"})
		}},
		{"yelp_business", func() (*Response, error) {
			return client.YelpBusiness(ctx, &YelpBusinessParams{Query: "https://www.yelp.com/biz/novela-san-francisco-2"})
		}},
		{"yelp_reviews", func() (*Response, error) {
			return client.YelpReviews(ctx, &YelpReviewsParams{Query: "cX5dOMkwZ5rqWbeIJpw_Ig"})
		}},
		{"yelp_search", func() (*Response, error) {
			return client.YelpSearch(ctx, &YelpSearchParams{Query: "https://www.yelp.com/search?find_desc=Cocktail+Bars&find_loc=San+Francisco%2C+CA"})
		}},
		{"zalando_product", func() (*Response, error) { return client.ZalandoProduct(ctx, &ZalandoProductParams{Query: "test"}) }},
		{"zalando_search", func() (*Response, error) { return client.ZalandoSearch(ctx, &ZalandoSearchParams{Query: "test"}) }},
		{"zapimoveis_ad", func() (*Response, error) {
			return client.ZapimoveisAd(ctx, &ZapimoveisAdParams{Query: "https://www.zapimoveis.com.br/imovel/venda-apartamento-3-quartos-mobiliado-jardim-paulista-zona-sul-sao-paulo-sp-170m2-id-2912096343/"})
		}},
		{"zapimoveis_search", func() (*Response, error) {
			return client.ZapimoveisSearch(ctx, &ZapimoveisSearchParams{Query: "São Paulo"})
		}},
		{"zazzle_product", func() (*Response, error) {
			return client.ZazzleProduct(ctx, &ZazzleProductParams{Query: "https://www.zazzle.com/branded_logo_two_tone_coffee_mug-256528848440338952."})
		}},
		{"zazzle_search", func() (*Response, error) {
			return client.ZazzleSearch(ctx, &ZazzleSearchParams{Query: "coffee mug. A product URL returns 400."})
		}},
		{"zillow_property", func() (*Response, error) {
			return client.ZillowProperty(ctx, &ZillowPropertyParams{Query: "https://www.zillow.com/homedetails/20-Kyle-Ct-Staten-Island-NY-10312/32361983_zpid/"})
		}},
		{"zillow_search", func() (*Response, error) {
			return client.ZillowSearch(ctx, &ZillowSearchParams{Query: "https://www.zillow.com/staten-island-ny/"})
		}},
		{"zonaprop_property", func() (*Response, error) {
			return client.ZonapropProperty(ctx, &ZonapropPropertyParams{Query: "https://www.zonaprop.com.ar/propiedades/clasificado/veclapin-venta-departamento-2-ambientes-villa-crespo-59096735.html"})
		}},
		{"zonaprop_search", func() (*Response, error) {
			return client.ZonapropSearch(ctx, &ZonapropSearchParams{Query: "capital federal"})
		}},
		{"zoopla_property", func() (*Response, error) {
			return client.ZooplaProperty(ctx, &ZooplaPropertyParams{Query: "https://www.zoopla.co.uk/to-rent/details/73119609/"})
		}},
		{"zoopla_search", func() (*Response, error) {
			return client.ZooplaSearch(ctx, &ZooplaSearchParams{Query: "https://www.zoopla.co.uk/for-sale/property/manchester/"})
		}},
		{"zooplus_product", func() (*Response, error) { return client.ZooplusProduct(ctx, &ZooplusProductParams{Query: "705321"}) }},
		{"zooplus_search", func() (*Response, error) { return client.ZooplusSearch(ctx, &ZooplusSearchParams{Query: "croquettes"}) }},
		{"zoro_product", func() (*Response, error) {
			return client.ZoroProduct(ctx, &ZoroProductParams{Query: "https://www.zoro.com/3m-safety-glasses-securefit-200-series-scotchgard-anti-fog-frameless-blue-temples-clear-lens-sf201sgaf-blu/i/G1937045/"})
		}},
		{"zoro_search", func() (*Response, error) { return client.ZoroSearch(ctx, &ZoroSearchParams{Query: "safety glasses"}) }},
	}
	for i, check := range checks {
		if _, err := check.call(); err != nil {
			t.Fatalf("%s: %v", check.name, err)
		}
		ep := endpoints[check.name]
		request := (*calls)[i].request
		if request.URL.Path != strings.ReplaceAll(ep.path, "{id}", "test") || request.Method != ep.methods[0] {
			t.Fatalf("%s: unexpected %s %s", check.name, request.Method, request.URL.Path)
		}
	}
	if len(checks) != len(endpoints) {
		t.Fatalf("%d checks for %d endpoints", len(checks), len(endpoints))
	}
}

func TestBinaryResponse(t *testing.T) {
	client, _ := newTestClient(t, func(*http.Request) *http.Response {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"image/png"}}, Body: io.NopCloser(strings.NewReader("\x89PNG"))}
	})
	response, err := client.Request(context.Background(), "GET", "/v1/anything", nil)
	if err != nil {
		t.Fatal(err)
	}
	if response.IsJSON || string(response.Body) != "\x89PNG" || response.ContentType != "image/png" {
		t.Fatalf("unexpected response %+v", response)
	}
}

func TestNonJSONSuccessForJSONOperation(t *testing.T) {
	client, _ := newTestClient(t, func(*http.Request) *http.Response {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"text/html"}}, Body: io.NopCloser(strings.NewReader("<html>"))}
	})
	ctx := context.Background()
	_, err := client.AmazonProduct(ctx, &AmazonProductParams{Query: "B09DFCB66S"})
	var decodingError *ResponseDecodingError
	if !errors.As(err, &decodingError) {
		t.Fatalf("expected ResponseDecodingError, got %v", err)
	}
}

func TestAPIError(t *testing.T) {
	client, _ := newTestClient(t, func(*http.Request) *http.Response {
		return jsonResponse(401, `{"error":"Invalid API Key"}`)
	})
	_, err := client.Request(context.Background(), "GET", "/v1/usage", nil)
	apiError, ok := IsAPIError(err)
	if !ok || apiError.StatusCode != 401 || apiError.Message != "Invalid API Key" {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestTransportError(t *testing.T) {
	client, err := NewClient("k", &ClientOptions{MaxRetries: -1, HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), "GET", "/v1/usage", nil)
	var transportError *TransportError
	if !errors.As(err, &transportError) {
		t.Fatalf("expected TransportError, got %v", err)
	}
}

func TestTimeout(t *testing.T) {
	client, err := NewClient("k", &ClientOptions{Timeout: time.Millisecond, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), "GET", "/v1/usage", nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestRetries(t *testing.T) {
	statuses := []int{503, 429, 200}
	var calls int
	client, err := NewClient("k", &ClientOptions{RetryDelay: time.Millisecond, HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("connection reset")
		}
		status := statuses[0]
		statuses = statuses[1:]
		response := jsonResponse(status, `{}`)
		if status == 429 {
			response.Header.Set("Retry-After", "0")
		}
		return response, nil
	})}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Request(context.Background(), "POST", "/v1/usage", map[string]any{"q": "x"}); err != nil || calls != 4 {
		t.Fatalf("expected success after 4 calls, got %v after %d", err, calls)
	}
}

func TestRetryLimitsAndClientErrors(t *testing.T) {
	newClient := func(status int, options ...RequestOption) (int, error) {
		var calls int
		client, _ := NewClient("k", &ClientOptions{MaxRetries: 2, RetryDelay: time.Millisecond, HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return jsonResponse(status, `{"error":"x"}`), nil
		})}})
		_, err := client.Request(context.Background(), "GET", "/v1/usage", nil, options...)
		return calls, err
	}
	if calls, err := newClient(503); calls != 3 || err == nil {
		t.Fatalf("503: %d calls, %v", calls, err)
	}
	if calls, _ := newClient(402); calls != 1 {
		t.Fatalf("402 should not be retried, got %d calls", calls)
	}
	if calls, _ := newClient(500, WithMaxRetries(0)); calls != 1 {
		t.Fatalf("WithMaxRetries(0) should disable retries, got %d calls", calls)
	}
}

func TestRateLimitRetries(t *testing.T) {
	cases := []struct {
		message string
		calls   int
	}{
		{"Rate limit exceeded: You've exceeded the rate limit on your subscription", 2},
		{"Rate limit exceeded for the API key: quota daily", 1},
		{"Invalid API Key", 1},
	}
	for _, c := range cases {
		calls := 0
		client, _ := NewClient("k", &ClientOptions{RetryDelay: time.Millisecond, HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				body, _ := json.Marshal(map[string]string{"error": c.message})
				return jsonResponse(401, string(body)), nil
			}
			return jsonResponse(200, `{}`), nil
		})}})
		_, _ = client.Request(context.Background(), "GET", "/v1/usage", nil)
		if calls != c.calls {
			t.Fatalf("%q: %d calls, want %d", c.message, calls, c.calls)
		}
	}
}

func TestGlobalParameters(t *testing.T) {
	client, calls := newTestClient(t, func(*http.Request) *http.Response { return jsonResponse(200, `{"job_id":"j1"}`) })
	ctx := context.Background()
	if _, err := client.AmazonProduct(ctx, &AmazonProductParams{Query: "B09DFCB66S", Fields: String("a,b.c"), IsAsync: Bool(true), SoftFail: Bool(false)}); err != nil {
		t.Fatal(err)
	}
	query := (*calls)[0].request.URL.Query()
	if query.Get("fields") != "a,b.c" || query.Get("is_async") != "true" || query.Get("soft_fail") != "false" {
		t.Fatalf("unexpected query %v", query)
	}
}

func TestBatch(t *testing.T) {
	var mu sync.Mutex
	running, peak := 0, 0
	results := Batch(context.Background(), []int{1, 2, 3, 4, 5, 6}, 2, func(_ context.Context, n int) (int, error) {
		mu.Lock()
		running++
		peak = max(peak, running)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		mu.Lock()
		running--
		mu.Unlock()
		if n == 4 {
			return 0, errors.New("boom")
		}
		return n * 10, nil
	})
	if peak != 2 {
		t.Fatalf("peak concurrency %d", peak)
	}
	for i, r := range results {
		if r.Index != i || (i == 3) != (r.Err != nil) || (r.Err == nil && r.Value != (i+1)*10) {
			t.Fatalf("unexpected result %d: %+v", i, r)
		}
	}
}

func TestDualOperationCanUsePost(t *testing.T) {
	client, calls := newTestClient(t, okJSON)
	ctx := context.Background()
	if _, err := client.AbcnetauArticle(ctx, &AbcnetauArticleParams{Query: "https://www.abc.net.au/news/2026-12-06/nsw-we-are-one-hanukkah-event-honour-bondi-terror-attack-victims/107467442"}, WithMethod("POST")); err != nil {
		t.Fatal(err)
	}
	call := (*calls)[0]
	if call.request.Method != "POST" || len(call.body) == 0 || call.request.URL.RawQuery != "" {
		t.Fatalf("unexpected request %s %q", call.request.Method, call.body)
	}
}

func TestWaitForJob(t *testing.T) {
	statuses := []string{"Queued", "Running", "CompletedJob"}
	client, calls := newTestClient(t, func(*http.Request) *http.Response {
		status := statuses[0]
		statuses = statuses[1:]
		return jsonResponse(200, `{"status":"`+status+`","progress":50}`)
	})
	seen := 0
	response, err := client.WaitForJob(context.Background(), "abc", &WaitForJobOptions{Interval: time.Millisecond, OnProgress: func(map[string]any) { seen++ }})
	if err != nil {
		t.Fatal(err)
	}
	job, _ := response.Map()
	if job["status"] != "CompletedJob" || len(*calls) != 3 || seen != 3 || (*calls)[0].request.URL.Path != "/v1/jobs/abc" {
		t.Fatalf("unexpected job %v after %d calls", job, len(*calls))
	}
}

func TestWaitForJobTimesOut(t *testing.T) {
	client, _ := newTestClient(t, func(*http.Request) *http.Response { return jsonResponse(200, `{"status":"Running"}`) })
	_, err := client.WaitForJob(context.Background(), "abc", &WaitForJobOptions{Interval: 10 * time.Millisecond, Timeout: time.Millisecond})
	var timeoutError *JobTimeoutError
	if !errors.As(err, &timeoutError) {
		t.Fatalf("expected JobTimeoutError, got %v", err)
	}
}
