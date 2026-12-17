// Code generated from the Piloterr OpenAPI document. DO NOT EDIT.

package piloterr

import "context"

// AbcnetauArticle — ABC News Australia Article. Read one ABC News Australia story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/abcnetau/article
func (c *Client) AbcnetauArticle(ctx context.Context, params *AbcnetauArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["abcnetau_article"], params.params(), options)
}

// AbcnetauSearch — ABC News Australia Search. List ABC News Australia stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/abcnetau/search
func (c *Client) AbcnetauSearch(ctx context.Context, params *AbcnetauSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["abcnetau_search"], params.params(), options)
}

// AboutyouProduct — About You Product. Read one About You product from a product URL or a keyword. A keyword opens the first search hit. Set region when the query does not already name the shop. Credit cost: 200 credits per call.
//
// GET / POST /v2/aboutyou/product
func (c *Client) AboutyouProduct(ctx context.Context, params *AboutyouProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aboutyou_product"], params.params(), options)
}

// AboutyouSearch — About You Search. Search an About You shop with a keyword or a search URL. Pick the country with region, or let a full link choose the shop. Cards include brand, price, and the product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/aboutyou/search
func (c *Client) AboutyouSearch(ctx context.Context, params *AboutyouSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aboutyou_search"], params.params(), options)
}

// ActionProduct — Action Product. Action Product API: fetch full product page data from a product ID or URL on Action.com. Returns pricing, specs, images, breadcrumbs and availability via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/action/product
func (c *Client) ActionProduct(ctx context.Context, params *ActionProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["action_product"], params.params(), options)
}

// ActionSearch — Action Search. Action Search API: search product listings by keyword or URL on Action.com across European locales. Returns prices, images, locale, currency and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/action/search
func (c *Client) ActionSearch(ctx context.Context, params *ActionSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["action_search"], params.params(), options)
}

// ActuenvironnementArticle — Actu-Environnement Article. Read one Actu-Environnement story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/actuenvironnement/article
func (c *Client) ActuenvironnementArticle(ctx context.Context, params *ActuenvironnementArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["actuenvironnement_article"], params.params(), options)
}

// ActuenvironnementSearch — Actu-Environnement Search. List Actu-Environnement stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/actuenvironnement/search
func (c *Client) ActuenvironnementSearch(ctx context.Context, params *ActuenvironnementSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["actuenvironnement_search"], params.params(), options)
}

// AdidasProduct — Adidas Product. Read an adidas.fr product, including the selling price and the sizes shown on the page. Credit cost: 200 credits per call.
//
// GET / POST /v2/adidas/product
func (c *Client) AdidasProduct(ctx context.Context, params *AdidasProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["adidas_product"], params.params(), options)
}

// AdidasSearch — Adidas Search. Search adidas.fr by keyword and return product cards with the current selling price. Credit cost: 200 credits per call.
//
// GET / POST /v2/adidas/search
func (c *Client) AdidasSearch(ctx context.Context, params *AdidasSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["adidas_search"], params.params(), options)
}

// AeromotorsProduct — Aeromotors Product. One car part from aeromotors.fi. query is the full product URL. Prices stay in euros. Credit cost: 200 credits per call.
//
// GET / POST /v2/aeromotors/product
func (c *Client) AeromotorsProduct(ctx context.Context, params *AeromotorsProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aeromotors_product"], params.params(), options)
}

// AeromotorsSearch — Aeromotors Search. Car parts and accessories on aeromotors.fi. query is a parts keyword such as bosch, or a full search URL. page starts at 1. Credit cost: 200 credits per call.
//
// GET / POST /v2/aeromotors/search
func (c *Client) AeromotorsSearch(ctx context.Context, params *AeromotorsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aeromotors_search"], params.params(), options)
}

// AidaSearch — AIDA Cruise Search. Search AIDA cruises on aida.de. Returns dated departures with ship, ports, price in EUR, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/aida/search
func (c *Client) AidaSearch(ctx context.Context, params *AidaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aida_search"], params.params(), options)
}

// AldiProduct — Aldi Product. Aldi Product API: fetch full product page data from an Aldi URL or path slug. Returns pricing, images, description, category and cooling flags. Credit cost: 100 credits per call.
//
// GET / POST /v2/aldi/product
func (c *Client) AldiProduct(ctx context.Context, params *AldiProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aldi_product"], params.params(), options)
}

// AldiSearch — Aldi Search. Aldi Search API: list products from an Aldi category page URL or path across FR, DE, NL and Canarias shops. Returns prices, thumbnails and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/aldi/search
func (c *Client) AldiSearch(ctx context.Context, params *AldiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aldi_search"], params.params(), options)
}

// AlibabaProduct — Alibaba Product. Alibaba Product API. Fetch a full B2B product page by URL or product ID with optional locale subdomain. Browser rendering returns tiered pricing, seller profile and lead times. Credit cost: 200 credits per call.
//
// GET / POST /v2/alibaba/product
func (c *Client) AlibabaProduct(ctx context.Context, params *AlibabaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["alibaba_product"], params.params(), options)
}

// AlibabaSearch — Alibaba Search. Alibaba Search API. Query B2B product listings by keyword or search URL across 17 locale subdomains. Request mode returns prices, MOQ, seller data and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/alibaba/search
func (c *Client) AlibabaSearch(ctx context.Context, params *AlibabaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["alibaba_search"], params.params(), options)
}

// AliexpressProduct — AliExpress Product. AliExpress Product API: scrape live /item/ product pages from a full URL. Get title, images, seller identity, pricing, specs, delivery, and FAQs as JSON via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/aliexpress/product
func (c *Client) AliexpressProduct(ctx context.Context, params *AliexpressProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aliexpress_product"], params.params(), options)
}

// AliexpressProductReviews — AliExpress Reviews. AliExpress Reviews API: list buyer reviews for a product id or item URL. Each review includes author, star rating, text, date, and photos when the buyer attached them. Credit cost: 100 credits per call.
//
// GET / POST /v2/aliexpress/product/reviews
func (c *Client) AliexpressProductReviews(ctx context.Context, params *AliexpressProductReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aliexpress_product_reviews"], params.params(), options)
}

// AliexpressSearch — AliExpress Search. AliExpress Search API: search by keyword or wholesale URL and get product listings with prices, ratings, sold counts, and pagination as JSON via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/aliexpress/search
func (c *Client) AliexpressSearch(ctx context.Context, params *AliexpressSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aliexpress_search"], params.params(), options)
}

// AliexpressStoreProduct — AliExpress Store Product. AliExpress Store Product API: list products from an AliExpress seller store by URL or store ID. Returns store metadata and product cards (~40 SSR items) as JSON via browser rendering. Pagination is not supported. Credit cost: 200 credits per call.
//
// GET / POST /v2/aliexpress/store/product
func (c *Client) AliexpressStoreProduct(ctx context.Context, params *AliexpressStoreProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aliexpress_store_product"], params.params(), options)
}

// AljazeeraArticle — Al Jazeera Article. Read one Al Jazeera story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/aljazeera/article
func (c *Client) AljazeeraArticle(ctx context.Context, params *AljazeeraArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aljazeera_article"], params.params(), options)
}

// AljazeeraSearch — Al Jazeera Search. List Al Jazeera stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/aljazeera/search
func (c *Client) AljazeeraSearch(ctx context.Context, params *AljazeeraSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["aljazeera_search"], params.params(), options)
}

// AllegroProduct — Allegro Product. Allegro Product API. Extract full product page data from allegro.pl by URL (/produkt/, /oferta/, /ogloszenie/). Browser rendering, 300 credits per call. Pair with Allegro Search (300 credits) for listing discovery. Credit cost: 300 credits per call.
//
// GET / POST /v2/allegro/product
func (c *Client) AllegroProduct(ctx context.Context, params *AllegroProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["allegro_product"], params.params(), options)
}

// AllegroSearch — Allegro Search. Allegro Search API. Query product listings by keyword, optional page number, or full allegro.pl listing URL. Returns results with prices, sellers, sponsorship flags and pagination. Credit cost: 300 credits per call.
//
// GET / POST /v2/allegro/search
func (c *Client) AllegroSearch(ctx context.Context, params *AllegroSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["allegro_search"], params.params(), options)
}

// AlmonitorArticle — Al-Monitor Article. Read one Al-Monitor story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/almonitor/article
func (c *Client) AlmonitorArticle(ctx context.Context, params *AlmonitorArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["almonitor_article"], params.params(), options)
}

// AlmonitorSearch — Al-Monitor Search. List Al-Monitor stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/almonitor/search
func (c *Client) AlmonitorSearch(ctx context.Context, params *AlmonitorSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["almonitor_search"], params.params(), options)
}

// AmazonProduct — Amazon Product. Efficiently extract product details from Amazon for dynamic retail insights, including price, stock, features, and seller data. Credit cost: 100 credits per call.
//
// GET / POST /v2/amazon/product
func (c *Client) AmazonProduct(ctx context.Context, params *AmazonProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["amazon_product"], params.params(), options)
}

// AmazonProductOffer — Amazon Product Offer. Efficiently extract details of third-party seller offers for any Amazon product across multiple marketplaces. Credit cost: 100 credits per call.
//
// GET / POST /v2/amazon/product/offer
func (c *Client) AmazonProductOffer(ctx context.Context, params *AmazonProductOfferParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["amazon_product_offer"], params.params(), options)
}

// AmazonSearch — Amazon Search. Efficiently scrape Amazon search results for real-time product data and insights across multiple Amazon marketplaces. Credit cost: 100 credits per call.
//
// GET / POST /v2/amazon/search
func (c *Client) AmazonSearch(ctx context.Context, params *AmazonSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["amazon_search"], params.params(), options)
}

// ApartmentsProperty — Apartments Property. Extract a full Apartments.com rental listing from a property URL, including amenities, gallery, description, geolocation, and unit details via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/apartments/property
func (c *Client) ApartmentsProperty(ctx context.Context, params *ApartmentsPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["apartments_property"], params.params(), options)
}

// ApartmentsSearch — Apartments Search. Search Apartments.com rentals from a full city or browse URL and retrieve prices, photos, addresses, phone numbers, and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/apartments/search
func (c *Client) ApartmentsSearch(ctx context.Context, params *ApartmentsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["apartments_search"], params.params(), options)
}

// ApoteaProduct — Apotea Product. One product on apotea.se. query is the full product URL. Prices stay in SEK. Alvedon 500 mg 20 tablets is 34 kr, brand Alvedon, sku 5212, availability Fler än 100 st i lager. Credit cost: 200 credits per call.
//
// GET / POST /v2/apotea/product
func (c *Client) ApoteaProduct(ctx context.Context, params *ApoteaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["apotea_product"], params.params(), options)
}

// ApoteaSearch — Apotea Search. Search apotea.se. query is a keyword such as alvedon, or a full search URL. Prices stay in SEK. Credit cost: 200 credits per call.
//
// GET / POST /v2/apotea/search
func (c *Client) ApoteaSearch(ctx context.Context, params *ApoteaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["apotea_search"], params.params(), options)
}

// ArgenpropProperty — Argenprop Property. Read one Argenprop listing from its URL or id. You get price, address, rooms, expenses, and the agent when the page shows them. Credit cost: 100 credits per call.
//
// GET / POST /v2/argenprop/property
func (c *Client) ArgenpropProperty(ctx context.Context, params *ArgenpropPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["argenprop_property"], params.params(), options)
}

// ArgenpropSearch — Argenprop Search. Search Argenprop by neighbourhood or city. Set operation to venta or alquiler, and property_type such as departamentos or casas. Page with pagina. Credit cost: 100 credits per call.
//
// GET / POST /v2/argenprop/search
func (c *Client) ArgenpropSearch(ctx context.Context, params *ArgenpropSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["argenprop_search"], params.params(), options)
}

// ArgosProduct — Argos Product. Read one Argos UK product. Pass the numeric product id in query, or the product URL. You get the price in pounds, brand, rating, and images. Credit cost: 200 credits per call.
//
// GET / POST /v2/argos/product
func (c *Client) ArgosProduct(ctx context.Context, params *ArgosProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["argos_product"], params.params(), options)
}

// ArgosSearch — Argos Search. Search the Argos UK catalogue by keyword and page the results. Prices are in pounds. A one-word query that Argos turns into a brand page with no product cards returns no results. Credit cost: 200 credits per call.
//
// GET / POST /v2/argos/search
func (c *Client) ArgosSearch(ctx context.Context, params *ArgosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["argos_search"], params.params(), options)
}

// ArstechnicaArticle — Ars Technica Article. Read one Ars Technica story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/arstechnica/article
func (c *Client) ArstechnicaArticle(ctx context.Context, params *ArstechnicaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["arstechnica_article"], params.params(), options)
}

// ArstechnicaSearch — Ars Technica Search. List Ars Technica stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/arstechnica/search
func (c *Client) ArstechnicaSearch(ctx context.Context, params *ArstechnicaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["arstechnica_search"], params.params(), options)
}

// ArxivPaper — arXiv Paper. Fetch one arXiv paper by id or by an abs, pdf, or html URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/arxiv/paper
func (c *Client) ArxivPaper(ctx context.Context, params *ArxivPaperParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["arxiv_paper"], params.params(), options)
}

// ArxivSearch — arXiv Search. Search arXiv papers by keyword, author query such as au:einstein, or arXiv id. A paper URL returns 400. Page through results when the match count is large. Credit cost: 100 credits per call.
//
// GET / POST /v2/arxiv/search
func (c *Client) ArxivSearch(ctx context.Context, params *ArxivSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["arxiv_search"], params.params(), options)
}

// AsahiArticle — The Asahi Shimbun Article. Read one The Asahi Shimbun story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/asahi/article
func (c *Client) AsahiArticle(ctx context.Context, params *AsahiArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["asahi_article"], params.params(), options)
}

// AsahiSearch — The Asahi Shimbun Search. List The Asahi Shimbun stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/asahi/search
func (c *Client) AsahiSearch(ctx context.Context, params *AsahiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["asahi_search"], params.params(), options)
}

// AsosProduct — ASOS Product. Read an ASOS product, including the selling price and sizes in stock. Credit cost: 100 credits per call.
//
// GET / POST /v2/asos/product
func (c *Client) AsosProduct(ctx context.Context, params *AsosProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["asos_product"], params.params(), options)
}

// AsosSearch — ASOS Search. Search ASOS by keyword and return product cards with the current selling price. Credit cost: 100 credits per call.
//
// GET / POST /v2/asos/search
func (c *Client) AsosSearch(ctx context.Context, params *AsosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["asos_search"], params.params(), options)
}

// AuchanProduct — Auchan Product. Effortlessly extract product details from Auchan for dynamic business insights, including nutritional information, ingredients, ratings, and reviews. Credit cost: 200 credits per call.
//
// GET / POST /v2/auchan/product
func (c *Client) AuchanProduct(ctx context.Context, params *AuchanProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["auchan_product"], params.params(), options)
}

// AuchanSearch — Auchan Search. Extract Auchan product listings from keyword searches for insightful market analysis and competitive edge. Credit cost: 200 credits per call.
//
// GET / POST /v2/auchan/search
func (c *Client) AuchanSearch(ctx context.Context, params *AuchanSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["auchan_search"], params.params(), options)
}

// AutoblogArticle — Autoblog Article. Read one Autoblog story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/autoblog/article
func (c *Client) AutoblogArticle(ctx context.Context, params *AutoblogArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoblog_article"], params.params(), options)
}

// AutoblogSearch — Autoblog Search. List Autoblog stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/autoblog/search
func (c *Client) AutoblogSearch(ctx context.Context, params *AutoblogSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoblog_search"], params.params(), options)
}

// AutodocProduct — Autodoc Product. Scrape Autodoc product pages: price, specs, EAN, images, compatibility, and TecDoc-related vehicle data via the Related endpoint. Credit cost: 200 credits per call.
//
// GET / POST /v2/autodoc/product
func (c *Client) AutodocProduct(ctx context.Context, params *AutodocProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autodoc_product"], params.params(), options)
}

// AutodocProductRelated — Autodoc Product Related. Vehicle fitment lines per maker for an Autodoc product. All parameters from Product fetch.params are required. Credit cost: 200 credits per call.
//
// GET / POST /v2/autodoc/product/related
func (c *Client) AutodocProductRelated(ctx context.Context, params *AutodocProductRelatedParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autodoc_product_related"], params.params(), options)
}

// AutodocSearch — Autodoc Search. Search Autodoc by URL: keyword pages use /search?keyword=… (e.g. frein on auto-doc.fr). Extract product cards, prices, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/autodoc/search
func (c *Client) AutodocSearch(ctx context.Context, params *AutodocSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autodoc_search"], params.params(), options)
}

// AutoeuropeResult — Auto Europe Result. Read one vehicle from an Auto Europe quote. Pass the offer id from Search, with the same pickup and dates. You get the supplier, the SIPP code, and the package prices. Credit cost: 100 credits per call.
//
// GET / POST /v2/autoeurope/result
func (c *Client) AutoeuropeResult(ctx context.Context, params *AutoeuropeResultParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoeurope_result"], params.params(), options)
}

// AutoeuropeSearch — Auto Europe Search. Quote a rental car on Auto Europe. Pass pickup, pickup date, and dropoff date. Region chooses the country site and its currency. The whole quote comes back on one page. Credit cost: 100 credits per call.
//
// GET / POST /v2/autoeurope/search
func (c *Client) AutoeuropeSearch(ctx context.Context, params *AutoeuropeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoeurope_search"], params.params(), options)
}

// Autoscout24Ad — AutoScout24 Ad. Read one AutoScout24 listing, including an inactive ad that still exposes the listing. Price, vehicle, seller, and location. (100 credits) Credit cost: 100 credits per call.
//
// GET / POST /v2/autoscout24/ad
func (c *Client) Autoscout24Ad(ctx context.Context, params *Autoscout24AdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoscout24_ad"], params.params(), options)
}

// Autoscout24Search — AutoScout24 Search. Search AutoScout24 listings from a search URL. Each card has make, model, numeric price, mileage, and the listing URL. (100 credits) Credit cost: 100 credits per call.
//
// GET / POST /v2/autoscout24/search
func (c *Client) Autoscout24Search(ctx context.Context, params *Autoscout24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autoscout24_search"], params.params(), options)
}

// AutotraderAd — Autotrader Ad. Extract full vehicle details from an AutoTrader UK car-details URL, including price, specs, gallery, seller, and description via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/autotrader/ad
func (c *Client) AutotraderAd(ctx context.Context, params *AutotraderAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autotrader_ad"], params.params(), options)
}

// AutotraderSearch — Autotrader Search. Search AutoTrader UK listings from a car-search URL and retrieve prices, specs, photos, seller info, and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/autotrader/search
func (c *Client) AutotraderSearch(ctx context.Context, params *AutotraderSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["autotrader_search"], params.params(), options)
}

// BbcArticle — BBC Article. Read one BBC story: headline, byline, timestamps, topics, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/bbc/article
func (c *Client) BbcArticle(ctx context.Context, params *BbcArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bbc_article"], params.params(), options)
}

// BbcSearch — BBC Search. List BBC News stories from the front page, a section URL, or a keyword search. Credit cost: 100 credits per call.
//
// GET / POST /v2/bbc/search
func (c *Client) BbcSearch(ctx context.Context, params *BbcSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bbc_search"], params.params(), options)
}

// BellingcatArticle — Bellingcat Article. Read one Bellingcat story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/bellingcat/article
func (c *Client) BellingcatArticle(ctx context.Context, params *BellingcatArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bellingcat_article"], params.params(), options)
}

// BellingcatSearch — Bellingcat Search. List Bellingcat stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/bellingcat/search
func (c *Client) BellingcatSearch(ctx context.Context, params *BellingcatSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bellingcat_search"], params.params(), options)
}

// BenzingaArticle — Benzinga Article. Read one Benzinga story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/benzinga/article
func (c *Client) BenzingaArticle(ctx context.Context, params *BenzingaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["benzinga_article"], params.params(), options)
}

// BenzingaSearch — Benzinga Search. List Benzinga stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/benzinga/search
func (c *Client) BenzingaSearch(ctx context.Context, params *BenzingaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["benzinga_search"], params.params(), options)
}

// BestbuyProduct — Best Buy Product. Get a Best Buy US or Canada product page: title, price, brand, stock, images, categories and specs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/bestbuy/product
func (c *Client) BestbuyProduct(ctx context.Context, params *BestbuyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bestbuy_product"], params.params(), options)
}

// BestbuyProductReviews — Best Buy Reviews. Get customer reviews for a Best Buy product URL: rating, review text, author, photos and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/bestbuy/product/reviews
func (c *Client) BestbuyProductReviews(ctx context.Context, params *BestbuyProductReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bestbuy_product_reviews"], params.params(), options)
}

// BestbuySearch — Best Buy Search. Search Best Buy US or Canada by keyword or search URL. Returns product listings with price, rating and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/bestbuy/search
func (c *Client) BestbuySearch(ctx context.Context, params *BestbuySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bestbuy_search"], params.params(), options)
}

// BetalistSearch — BetaList Search. Search BetaList startups by keyword or open a listing page. Credit cost: 100 credits per call.
//
// GET / POST /v2/betalist/search
func (c *Client) BetalistSearch(ctx context.Context, params *BetalistSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["betalist_search"], params.params(), options)
}

// BetalistStartup — BetaList Startup. Get one BetaList startup, including its pitch, makers, and topics. Credit cost: 100 credits per call.
//
// GET / POST /v2/betalist/startup
func (c *Client) BetalistStartup(ctx context.Context, params *BetalistStartupParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["betalist_startup"], params.params(), options)
}

// BfmtvArticle — BFM Économie Article. Read one BFM Économie story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/bfmtv/article
func (c *Client) BfmtvArticle(ctx context.Context, params *BfmtvArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bfmtv_article"], params.params(), options)
}

// BfmtvSearch — BFM Économie Search. List BFM Économie stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/bfmtv/search
func (c *Client) BfmtvSearch(ctx context.Context, params *BfmtvSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bfmtv_search"], params.params(), options)
}

// BhphotovideoProduct — B&H Photo Video Product. Read a B&H Photo Video product from its URL or id. Returns price, rating, specifications, and box contents. Credit cost: 100 credits per call.
//
// GET / POST /v2/bhphotovideo/product
func (c *Client) BhphotovideoProduct(ctx context.Context, params *BhphotovideoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bhphotovideo_product"], params.params(), options)
}

// BhphotovideoSearch — B&H Photo Video Search. Search B&H Photo Video by keyword or search URL. Returns BH numbers, dollar prices, and a next page URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/bhphotovideo/search
func (c *Client) BhphotovideoSearch(ctx context.Context, params *BhphotovideoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bhphotovideo_search"], params.params(), options)
}

// BigmatProduct — BigMat Product. One BigMat product. query is the full product URL. The country is read from the host. Credit cost: 100 credits per call.
//
// GET / POST /v2/bigmat/product
func (c *Client) BigmatProduct(ctx context.Context, params *BigmatProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bigmat_product"], params.params(), options)
}

// BigmatSearch — BigMat Search. Product search on the BigMat country sites. query is the keyword. region is fr, be, it, es, pt, or cz. page starts at 1. Credit cost: 100 credits per call.
//
// GET / POST /v2/bigmat/search
func (c *Client) BigmatSearch(ctx context.Context, params *BigmatSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bigmat_search"], params.params(), options)
}

// BildArticle — Bild Article. Read one Bild story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/bild/article
func (c *Client) BildArticle(ctx context.Context, params *BildArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bild_article"], params.params(), options)
}

// BildSearch — Bild Search. List Bild stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/bild/search
func (c *Client) BildSearch(ctx context.Context, params *BildSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bild_search"], params.params(), options)
}

// BillboardArticle — Billboard Article. Read one Billboard story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/billboard/article
func (c *Client) BillboardArticle(ctx context.Context, params *BillboardArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["billboard_article"], params.params(), options)
}

// BillboardSearch — Billboard Search. List Billboard stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/billboard/search
func (c *Client) BillboardSearch(ctx context.Context, params *BillboardSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["billboard_search"], params.params(), options)
}

// BingSearch — Bing Search. Scrape real-time Bing search results with full control over location, language, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/bing/search
func (c *Client) BingSearch(ctx context.Context, params *BingSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bing_search"], params.params(), options)
}

// BiopharmadiveArticle — BioPharma Dive Article. Read one BioPharma Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/biopharmadive/article
func (c *Client) BiopharmadiveArticle(ctx context.Context, params *BiopharmadiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["biopharmadive_article"], params.params(), options)
}

// BiopharmadiveSearch — BioPharma Dive Search. List BioPharma Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/biopharmadive/search
func (c *Client) BiopharmadiveSearch(ctx context.Context, params *BiopharmadiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["biopharmadive_search"], params.params(), options)
}

// BitibaProduct — Bitiba Product. Read one product from a live Bitiba shop, including the selected variant price and the pack list. Credit cost: 100 credits per call.
//
// GET / POST /v2/bitiba/product
func (c *Client) BitibaProduct(ctx context.Context, params *BitibaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bitiba_product"], params.params(), options)
}

// BitibaSearch — Bitiba Search. Search a live Bitiba country shop. Germany is the default. www.bitiba.com is closed and returns 400. Credit cost: 100 credits per call.
//
// GET / POST /v2/bitiba/search
func (c *Client) BitibaSearch(ctx context.Context, params *BitibaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bitiba_search"], params.params(), options)
}

// BlandAd — Bland Ad. One Bland ad. query is the full /til-solu/ URL from search. Prices stay in ISK. Credit cost: 100 credits per call.
//
// GET / POST /v2/bland/ad
func (c *Client) BlandAd(ctx context.Context, params *BlandAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bland_ad"], params.params(), options)
}

// BlandSearch — Bland Search. Classified ads on bland.is. query is a keyword such as iphone, or a full search URL. page starts at 1. Prices stay in ISK. Credit cost: 100 credits per call.
//
// GET / POST /v2/bland/search
func (c *Client) BlandSearch(ctx context.Context, params *BlandSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bland_search"], params.params(), options)
}

// BleacherreportArticle — Bleacher Report Article. Read one Bleacher Report story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/bleacherreport/article
func (c *Client) BleacherreportArticle(ctx context.Context, params *BleacherreportArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bleacherreport_article"], params.params(), options)
}

// BleacherreportSearch — Bleacher Report Search. List Bleacher Report stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/bleacherreport/search
func (c *Client) BleacherreportSearch(ctx context.Context, params *BleacherreportSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bleacherreport_search"], params.params(), options)
}

// BleepingcomputerArticle — BleepingComputer Article. Read one BleepingComputer story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/bleepingcomputer/article
func (c *Client) BleepingcomputerArticle(ctx context.Context, params *BleepingcomputerArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bleepingcomputer_article"], params.params(), options)
}

// BleepingcomputerSearch — BleepingComputer Search. List BleepingComputer stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/bleepingcomputer/search
func (c *Client) BleepingcomputerSearch(ctx context.Context, params *BleepingcomputerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bleepingcomputer_search"], params.params(), options)
}

// BlocketAd — Blocket Ad. One Blocket classified. query is the full ad URL from a search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/blocket/ad
func (c *Client) BlocketAd(ctx context.Context, params *BlocketAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["blocket_ad"], params.params(), options)
}

// BlocketSearch — Blocket Search. Blocket classifieds search. query is a keyword such as cykel, or a results URL. page starts at 1. Blocket Till salu, the general for-sale marketplace at /recommerce/forsale. Mobility, including cars, is not searched. Credit cost: 200 credits per call.
//
// GET / POST /v2/blocket/search
func (c *Client) BlocketSearch(ctx context.Context, params *BlocketSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["blocket_search"], params.params(), options)
}

// BolProduct — Bol Product. Read one bol.com product by URL or product id, in nl, be-nl, or be-fr. You get the selling price, the list price, and the seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/bol/product
func (c *Client) BolProduct(ctx context.Context, params *BolProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bol_product"], params.params(), options)
}

// BolSearch — Bol Search. Search bol.com by keyword. Region is nl, be-nl, or be-fr. Page the product cards. Sponsored ads can repeat across pages. Credit cost: 200 credits per call.
//
// GET / POST /v2/bol/search
func (c *Client) BolSearch(ctx context.Context, params *BolSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bol_search"], params.params(), options)
}

// BookingAttractionInfo — Booking Attraction Info. One Booking.com attraction page. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/attraction/info
func (c *Client) BookingAttractionInfo(ctx context.Context, params *BookingAttractionInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_attraction_info"], params.params(), options)
}

// BookingAttractionSearch — Booking Attraction Search. Things to do on Booking.com for a city or an attractions search URL. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/attraction/search
func (c *Client) BookingAttractionSearch(ctx context.Context, params *BookingAttractionSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_attraction_search"], params.params(), options)
}

// BookingCarSearch — Booking Car Search. Car rental city rates and suppliers from Booking.com cars pages. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/car/search
func (c *Client) BookingCarSearch(ctx context.Context, params *BookingCarSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_car_search"], params.params(), options)
}

// BookingDestinationCountries — Booking Countries. Booking.com country index with hotel counts. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/destination/countries
func (c *Client) BookingDestinationCountries(ctx context.Context, params *BookingDestinationCountriesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_destination_countries"], params.params(), options)
}

// BookingDestinationInfo — Booking Destination. Booking hub for a country, region, city, district, landmark or airport URL. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/destination/info
func (c *Client) BookingDestinationInfo(ctx context.Context, params *BookingDestinationInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_destination_info"], params.params(), options)
}

// BookingFlightSearch — Booking Flight Search. Flight offers for an IATA pair such as PAR-LON, or a Booking flights URL. On an IATA pair, dates are optional. A flights URL is fetched as-is and dates are not applied. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/flight/search
func (c *Client) BookingFlightSearch(ctx context.Context, params *BookingFlightSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_flight_search"], params.params(), options)
}

// BookingHotelInfo — Booking Hotel Info. Property page: description, facilities, coordinates and photos for a Booking hotel URL. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/hotel/info
func (c *Client) BookingHotelInfo(ctx context.Context, params *BookingHotelInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_hotel_info"], params.params(), options)
}

// BookingHotelReviews — Booking Hotel Reviews. Guest comments for a Booking hotel URL. Featured reviews on the property page are used when the review list is not rendered. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/hotel/reviews
func (c *Client) BookingHotelReviews(ctx context.Context, params *BookingHotelReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_hotel_reviews"], params.params(), options)
}

// BookingHotelSearch — Booking Hotel Search. Search Booking.com stays by city name, or by a city, region, district, landmark, airport or search URL. A hotel page URL belongs on hotel info. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/hotel/search
func (c *Client) BookingHotelSearch(ctx context.Context, params *BookingHotelSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_hotel_search"], params.params(), options)
}

// BookingLocationSearch — Booking Location Search. Autocomplete a place name, or a Booking city URL such as https://www.booking.com/city/fr/paris.fr.html. The URL is read as the place name. return_page_source is not supported and returns 400. Credit cost: 300 credits per call.
//
// GET / POST /v2/booking/location/search
func (c *Client) BookingLocationSearch(ctx context.Context, params *BookingLocationSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["booking_location_search"], params.params(), options)
}

// BoulangerProduct — Boulanger Product. Read one Boulanger product from its URL or product id. You get price, brand, rating, seller, and specifications. Credit cost: 200 credits per call.
//
// GET / POST /v2/boulanger/product
func (c *Client) BoulangerProduct(ctx context.Context, params *BoulangerProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boulanger_product"], params.params(), options)
}

// BoulangerSearch — Boulanger Search. Search Boulanger by keyword and page the product grid. Cards include price, brand, seller, and the product URL. Credit cost: 200 credits per call.
//
// GET / POST /v2/boulanger/search
func (c *Client) BoulangerSearch(ctx context.Context, params *BoulangerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boulanger_search"], params.params(), options)
}

// BoursierArticle — Boursier.com Article. Read one Boursier.com story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/boursier/article
func (c *Client) BoursierArticle(ctx context.Context, params *BoursierArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boursier_article"], params.params(), options)
}

// BoursierSearch — Boursier.com Search. List Boursier.com stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/boursier/search
func (c *Client) BoursierSearch(ctx context.Context, params *BoursierSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boursier_search"], params.params(), options)
}

// BoursoramaArticle — Boursorama Article. Read one Boursorama story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/boursorama/article
func (c *Client) BoursoramaArticle(ctx context.Context, params *BoursoramaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boursorama_article"], params.params(), options)
}

// BoursoramaSearch — Boursorama Search. List Boursorama stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/boursorama/search
func (c *Client) BoursoramaSearch(ctx context.Context, params *BoursoramaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["boursorama_search"], params.params(), options)
}

// BraveSearch — Brave Search. Access the Brave search engine results directly through our efficient Piloterr service for reliable data scraping. Credit cost: 100 credits per call.
//
// GET / POST /v2/brave/search
func (c *Client) BraveSearch(ctx context.Context, params *BraveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["brave_search"], params.params(), options)
}

// BreakingdefenseArticle — Breaking Defense Article. Read one Breaking Defense story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/breakingdefense/article
func (c *Client) BreakingdefenseArticle(ctx context.Context, params *BreakingdefenseArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["breakingdefense_article"], params.params(), options)
}

// BreakingdefenseSearch — Breaking Defense Search. List Breaking Defense stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/breakingdefense/search
func (c *Client) BreakingdefenseSearch(ctx context.Context, params *BreakingdefenseSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["breakingdefense_search"], params.params(), options)
}

// BricklinkProduct — BrickLink Product. Read one BrickLink catalog item. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricklink/product
func (c *Client) BricklinkProduct(ctx context.Context, params *BricklinkProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricklink_product"], params.params(), options)
}

// BricklinkSearch — BrickLink Search. Search the BrickLink catalog. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricklink/search
func (c *Client) BricklinkSearch(ctx context.Context, params *BricklinkSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricklink_search"], params.params(), options)
}

// BrickwatchSearch — Brickwatch Search. Search Brickwatch France in English and return set cards with the current price. Credit cost: 200 credits per call.
//
// GET / POST /v2/brickwatch/search
func (c *Client) BrickwatchSearch(ctx context.Context, params *BrickwatchSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["brickwatch_search"], params.params(), options)
}

// BrickwatchSet — Brickwatch Set. Read a Brickwatch set, including the current price, the Lego retail price, and retailer offers. Credit cost: 200 credits per call.
//
// GET / POST /v2/brickwatch/set
func (c *Client) BrickwatchSet(ctx context.Context, params *BrickwatchSetParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["brickwatch_set"], params.params(), options)
}

// BricodepotProduct — Brico Dépôt Product. Read one Brico Dépôt product from its product URL. You get price, brand, SKU, and availability. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricodepot/product
func (c *Client) BricodepotProduct(ctx context.Context, params *BricodepotProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricodepot_product"], params.params(), options)
}

// BricodepotSearch — Brico Dépôt Search. Search Brico Dépôt with a /produits/ listing URL, not a keyword box. Page 2 is the same path with /2 at the end. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricodepot/search
func (c *Client) BricodepotSearch(ctx context.Context, params *BricodepotSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricodepot_search"], params.params(), options)
}

// BricoramaProduct — Bricorama Product. Read one Bricorama product from its URL. You get price, brand, and the product details. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricorama/product
func (c *Client) BricoramaProduct(ctx context.Context, params *BricoramaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricorama_product"], params.params(), options)
}

// BricoramaSearch — Bricorama Search. Search Bricorama by keyword or search URL and page the home-improvement grid. Credit cost: 100 credits per call.
//
// GET / POST /v2/bricorama/search
func (c *Client) BricoramaSearch(ctx context.Context, params *BricoramaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["bricorama_search"], params.params(), options)
}

// BusinessinsiderArticle — Business Insider Article. Read one Business Insider story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/businessinsider/article
func (c *Client) BusinessinsiderArticle(ctx context.Context, params *BusinessinsiderArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["businessinsider_article"], params.params(), options)
}

// BusinessinsiderSearch — Business Insider Search. List Business Insider stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/businessinsider/search
func (c *Client) BusinessinsiderSearch(ctx context.Context, params *BusinessinsiderSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["businessinsider_search"], params.params(), options)
}

// CanarymediaArticle — Canary Media Article. Read one Canary Media story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/canarymedia/article
func (c *Client) CanarymediaArticle(ctx context.Context, params *CanarymediaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["canarymedia_article"], params.params(), options)
}

// CanarymediaSearch — Canary Media Search. List Canary Media stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/canarymedia/search
func (c *Client) CanarymediaSearch(ctx context.Context, params *CanarymediaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["canarymedia_search"], params.params(), options)
}

// CapitalArticle — Capital Article. Read one Capital story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/capital/article
func (c *Client) CapitalArticle(ctx context.Context, params *CapitalArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["capital_article"], params.params(), options)
}

// CapitalSearch — Capital Search. List Capital stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/capital/search
func (c *Client) CapitalSearch(ctx context.Context, params *CapitalSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["capital_search"], params.params(), options)
}

// CapterraReviews — Capterra Reviews. Reviews for one Capterra product. query is the product URL, for example https://www.capterra.com/p/211559/Trello/, or the numeric product id. page starts at 1. Each result has title, date, reviewer_name, reviewer_role, reviewer_usage_durat… Credit cost: 100 credits per call.
//
// GET / POST /v2/capterra/reviews
func (c *Client) CapterraReviews(ctx context.Context, params *CapterraReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["capterra_reviews"], params.params(), options)
}

// CapterraSearch — Capterra Search. Products listed in one Capterra category. query is the category slug, for example project-management-software, or the category URL. page starts at 1. Each result has product_id, name, url, reviews_url, logo, rating, review_count, rating_br… Credit cost: 100 credits per call.
//
// GET / POST /v2/capterra/search
func (c *Client) CapterraSearch(ctx context.Context, params *CapterraSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["capterra_search"], params.params(), options)
}

// CarnivalSearch — Carnival Search. List Carnival cruise itineraries from the cruise search page: ship, ports, starting fare, and duration. Credit cost: 200 credits per call.
//
// GET / POST /v2/carnival/search
func (c *Client) CarnivalSearch(ctx context.Context, params *CarnivalSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["carnival_search"], params.params(), options)
}

// CarrefourProduct — Carrefour Product. Read one Carrefour.fr product from its page URL. Every product returns the same keys: price, brand, pack size, Nutriscore, categories, unit price, and customer reviews. Credit cost: 200 credits per call.
//
// GET / POST /v2/carrefour/product
func (c *Client) CarrefourProduct(ctx context.Context, params *CarrefourProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["carrefour_product"], params.params(), options)
}

// CarrefourSearch — Carrefour Search. Search for products on Carrefour by keyword or URL, returning structured listings with prices, ratings, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/carrefour/search
func (c *Client) CarrefourSearch(ctx context.Context, params *CarrefourSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["carrefour_search"], params.params(), options)
}

// CarrefourSuggest — Carrefour Suggest. Get product suggestions from Carrefour by keyword or EAN, returning matching products with pricing, availability, and product details. Credit cost: 100 credits per call.
//
// GET / POST /v2/carrefour/suggest
func (c *Client) CarrefourSuggest(ctx context.Context, params *CarrefourSuggestParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["carrefour_suggest"], params.params(), options)
}

// CastoramaProduct — Castorama Product. Read one Castorama product from its URL. You get price, brand, and specifications. Credit cost: 100 credits per call.
//
// GET / POST /v2/castorama/product
func (c *Client) CastoramaProduct(ctx context.Context, params *CastoramaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["castorama_product"], params.params(), options)
}

// CastoramaSearch — Castorama Search. Search Castorama by keyword or search URL and page the DIY listings. Cards include title, price, and product link. Credit cost: 100 credits per call.
//
// GET / POST /v2/castorama/search
func (c *Client) CastoramaSearch(ctx context.Context, params *CastoramaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["castorama_search"], params.params(), options)
}

// CbsnewsArticle — CBS News Article. Read one CBS News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cbsnews/article
func (c *Client) CbsnewsArticle(ctx context.Context, params *CbsnewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cbsnews_article"], params.params(), options)
}

// CbsnewsSearch — CBS News Search. List CBS News stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cbsnews/search
func (c *Client) CbsnewsSearch(ctx context.Context, params *CbsnewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cbsnews_search"], params.params(), options)
}

// CbssportsArticle — CBS Sports Article. Read one CBS Sports story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cbssports/article
func (c *Client) CbssportsArticle(ctx context.Context, params *CbssportsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cbssports_article"], params.params(), options)
}

// CbssportsSearch — CBS Sports Search. List CBS Sports stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cbssports/search
func (c *Client) CbssportsSearch(ctx context.Context, params *CbssportsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cbssports_search"], params.params(), options)
}

// CdiscountProduct — Cdiscount Product. Extract full product details from a Cdiscount product page, including price, seller, ratings, specifications, and offers. Credit cost: 200 credits per call.
//
// GET / POST /v2/cdiscount/product
func (c *Client) CdiscountProduct(ctx context.Context, params *CdiscountProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cdiscount_product"], params.params(), options)
}

// CdiscountProductOffer — Cdiscount Product Offer. Retrieve all marketplace seller offers for a Cdiscount product, including prices, seller ratings, shipping costs, and availability. Credit cost: 200 credits per call.
//
// GET / POST /v2/cdiscount/product/offer
func (c *Client) CdiscountProductOffer(ctx context.Context, params *CdiscountProductOfferParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cdiscount_product_offer"], params.params(), options)
}

// CdiscountSearch — Cdiscount Search. Extract product listings from Cdiscount search results or category pages for market intelligence and competitive analysis. Credit cost: 200 credits per call.
//
// GET / POST /v2/cdiscount/search
func (c *Client) CdiscountSearch(ctx context.Context, params *CdiscountSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cdiscount_search"], params.params(), options)
}

// CelebritycruisesSearch — Celebrity Cruises Search. Search Celebrity Cruises sailings from a listing URL or a search filter. locale selects the market. Each sailing includes the ship, nights, departure port, ports of call, and the average price per person. Credit cost: 200 credits per call.
//
// GET / POST /v2/celebritycruises/search
func (c *Client) CelebritycruisesSearch(ctx context.Context, params *CelebritycruisesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["celebritycruises_search"], params.params(), options)
}

// CentrisProperty — Centris Property. Read one Centris property from its URL or listing id. You get price, address, rooms, and the broker. Credit cost: 100 credits per call.
//
// GET / POST /v2/centris/property
func (c *Client) CentrisProperty(ctx context.Context, params *CentrisPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["centris_property"], params.params(), options)
}

// CentrisSearch — Centris Search. Search Centris listings by city or by a full results URL. Use the English or French path. Page through properties for sale. Credit cost: 100 credits per call.
//
// GET / POST /v2/centris/search
func (c *Client) CentrisSearch(ctx context.Context, params *CentrisSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["centris_search"], params.params(), options)
}

// CfnewsimmoArticle — CFNEWS Immo Article. Read one CFNEWS Immo story: headline, section, byline, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cfnewsimmo/article
func (c *Client) CfnewsimmoArticle(ctx context.Context, params *CfnewsimmoArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cfnewsimmo_article"], params.params(), options)
}

// CfnewsimmoSearch — CFNEWS Immo Search. List CFNEWS Immo stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cfnewsimmo/search
func (c *Client) CfnewsimmoSearch(ctx context.Context, params *CfnewsimmoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cfnewsimmo_search"], params.params(), options)
}

// CfodiveArticle — CFO Dive Article. Read one CFO Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cfodive/article
func (c *Client) CfodiveArticle(ctx context.Context, params *CfodiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cfodive_article"], params.params(), options)
}

// CfodiveSearch — CFO Dive Search. List CFO Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cfodive/search
func (c *Client) CfodiveSearch(ctx context.Context, params *CfodiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cfodive_search"], params.params(), options)
}

// ChallengesArticle — Challenges Article. Read one Challenges story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/challenges/article
func (c *Client) ChallengesArticle(ctx context.Context, params *ChallengesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["challenges_article"], params.params(), options)
}

// ChallengesSearch — Challenges Search. List Challenges stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/challenges/search
func (c *Client) ChallengesSearch(ctx context.Context, params *ChallengesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["challenges_search"], params.params(), options)
}

// ChewyProduct — Chewy Product. Read one Chewy product by URL or numeric id. The default mode is expert and returns the historical product cache. simple returns one snake_case product. Credit cost: 300 credits per call.
//
// GET / POST /v2/chewy/product
func (c *Client) ChewyProduct(ctx context.Context, params *ChewyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["chewy_product"], params.params(), options)
}

// ChewySearch — Chewy Search. Search Chewy by keyword or listing URL. The default mode is expert and returns the historical listing objects. simple returns short snake_case cards. Credit cost: 300 credits per call.
//
// GET / POST /v2/chewy/search
func (c *Client) ChewySearch(ctx context.Context, params *ChewySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["chewy_search"], params.params(), options)
}

// Chrono24Product — Chrono24 Product. Read a Chrono24 listing. Credit cost: 100 credits per call.
//
// GET / POST /v2/chrono24/product
func (c *Client) Chrono24Product(ctx context.Context, params *Chrono24ProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["chrono24_product"], params.params(), options)
}

// Chrono24Search — Chrono24 Search. Search Chrono24 listings by keyword and watch filters. Credit cost: 300 credits per call.
//
// GET / POST /v2/chrono24/search
func (c *Client) Chrono24Search(ctx context.Context, params *Chrono24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["chrono24_search"], params.params(), options)
}

// ClarinArticle — Clarín Article. Read one Clarín story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/clarin/article
func (c *Client) ClarinArticle(ctx context.Context, params *ClarinArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["clarin_article"], params.params(), options)
}

// ClarinSearch — Clarín Search. List Clarín stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/clarin/search
func (c *Client) ClarinSearch(ctx context.Context, params *ClarinSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["clarin_search"], params.params(), options)
}

// ClearedjobsJob — ClearedJobs Job. Fetch one cleared job by its URL or by a slug that ends in the numeric id. Credit cost: 100 credits per call.
//
// GET / POST /v2/clearedjobs/job
func (c *Client) ClearedjobsJob(ctx context.Context, params *ClearedjobsJobParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["clearedjobs_job"], params.params(), options)
}

// ClearedjobsSearch — ClearedJobs Search. Search cleared jobs by keyword. Only the first HTML page is available, so pagination.next is null and page 2 returns 404. Credit cost: 100 credits per call.
//
// GET / POST /v2/clearedjobs/search
func (c *Client) ClearedjobsSearch(ctx context.Context, params *ClearedjobsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["clearedjobs_search"], params.params(), options)
}

// ClimatehomeArticle — Climate Home News Article. Read one Climate Home News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/climatehome/article
func (c *Client) ClimatehomeArticle(ctx context.Context, params *ClimatehomeArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["climatehome_article"], params.params(), options)
}

// ClimatehomeSearch — Climate Home News Search. List Climate Home News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/climatehome/search
func (c *Client) ClimatehomeSearch(ctx context.Context, params *ClimatehomeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["climatehome_search"], params.params(), options)
}

// CnaArticle — CNA Article. Read one CNA story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cna/article
func (c *Client) CnaArticle(ctx context.Context, params *CnaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cna_article"], params.params(), options)
}

// CnaSearch — CNA Search. List CNA stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cna/search
func (c *Client) CnaSearch(ctx context.Context, params *CnaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cna_search"], params.params(), options)
}

// CnbcArticle — CNBC Article. Read one CNBC story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cnbc/article
func (c *Client) CnbcArticle(ctx context.Context, params *CnbcArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cnbc_article"], params.params(), options)
}

// CnbcSearch — CNBC Search. List CNBC stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cnbc/search
func (c *Client) CnbcSearch(ctx context.Context, params *CnbcSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cnbc_search"], params.params(), options)
}

// CnnArticle — CNN Article. Read one CNN story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cnn/article
func (c *Client) CnnArticle(ctx context.Context, params *CnnArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cnn_article"], params.params(), options)
}

// CnnSearch — CNN Search. List CNN stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cnn/search
func (c *Client) CnnSearch(ctx context.Context, params *CnnSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cnn_search"], params.params(), options)
}

// CointelegraphArticle — Cointelegraph Article. Read one Cointelegraph story. Credit cost: 100 credits per call.
//
// GET / POST /v2/cointelegraph/article
func (c *Client) CointelegraphArticle(ctx context.Context, params *CointelegraphArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cointelegraph_article"], params.params(), options)
}

// CointelegraphSearch — Cointelegraph Search. List Cointelegraph stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cointelegraph/search
func (c *Client) CointelegraphSearch(ctx context.Context, params *CointelegraphSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cointelegraph_search"], params.params(), options)
}

// Company — Company Database. Retrieve comprehensive company data including financials, technologies, social profiles, and location by domain name. Credit cost: 100 credits per call.
//
// GET / POST /v2/company
func (c *Client) Company(ctx context.Context, params *CompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["company"], params.params(), options)
}

// CoolblueProduct — Coolblue Product. Read one Coolblue product by article id or product URL, in the region of that shop. Credit cost: 100 credits per call.
//
// GET / POST /v2/coolblue/product
func (c *Client) CoolblueProduct(ctx context.Context, params *CoolblueProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["coolblue_product"], params.params(), options)
}

// CoolblueSearch — Coolblue Search. Search Coolblue with a product keyword. Region defaults to Belgium. Also use nl or de. Page through product cards. Credit cost: 100 credits per call.
//
// GET / POST /v2/coolblue/search
func (c *Client) CoolblueSearch(ctx context.Context, params *CoolblueSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["coolblue_search"], params.params(), options)
}

// CoolshopProduct — Coolshop Product. One product on www.coolshop.is, the Iceland shop. query is the full product URL. Credit cost: 200 credits per call.
//
// GET / POST /v2/coolshop/product
func (c *Client) CoolshopProduct(ctx context.Context, params *CoolshopProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["coolshop_product"], params.params(), options)
}

// CoolshopSearch — Coolshop Search. Product search on www.coolshop.is, the Iceland shop. query is keywords such as lego, or a full search URL. page starts at 1. Credit cost: 200 credits per call.
//
// GET / POST /v2/coolshop/search
func (c *Client) CoolshopSearch(ctx context.Context, params *CoolshopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["coolshop_search"], params.params(), options)
}

// CopartLot — Copart Lot. Copart Lot API: retrieve structured auction lot data by lot number or URL. Specs, damage, bids, photos, yard location and sale status across regional Copart sites. Credit cost: 200 credits per call.
//
// GET / POST /v2/copart/lot
func (c *Client) CopartLot(ctx context.Context, params *CopartLotParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["copart_lot"], params.params(), options)
}

// CopartSearch — Copart Search. Copart Search API: search auction lots by keyword or URL across Copart regional sites. Returns lot listings and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/copart/search
func (c *Client) CopartSearch(ctx context.Context, params *CopartSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["copart_search"], params.params(), options)
}

// CorriereArticle — Corriere della Sera Article. Read one Corriere della Sera story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/corriere/article
func (c *Client) CorriereArticle(ctx context.Context, params *CorriereArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["corriere_article"], params.params(), options)
}

// CorriereSearch — Corriere della Sera Search. List Corriere della Sera stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/corriere/search
func (c *Client) CorriereSearch(ctx context.Context, params *CorriereSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["corriere_search"], params.params(), options)
}

// CostacrociereSearch — Costa Crociere Search. Search Costa Crociere sailings for one market. A port keyword prefers the embark port. Each sailing includes the ship, dates, ports, and the public per-person price in that market's currency. Credit cost: 100 credits per call.
//
// GET / POST /v2/costacrociere/search
func (c *Client) CostacrociereSearch(ctx context.Context, params *CostacrociereSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["costacrociere_search"], params.params(), options)
}

// CostcoProduct — Costco Product. Costco Product API: fetch full product page data from a product ID or URL across regional Costco sites. Returns pricing, availability, ratings, images and breadcrumbs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/costco/product
func (c *Client) CostcoProduct(ctx context.Context, params *CostcoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["costco_product"], params.params(), options)
}

// CostcoSearch — Costco Search. Costco Search API: search product listings by keyword or URL across 13 regional Costco sites. Returns prices, availability, review counts and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/costco/search
func (c *Client) CostcoSearch(ctx context.Context, params *CostcoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["costco_search"], params.params(), options)
}

// CourthousenewsArticle — Courthouse News Article. Read one Courthouse News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/courthousenews/article
func (c *Client) CourthousenewsArticle(ctx context.Context, params *CourthousenewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["courthousenews_article"], params.params(), options)
}

// CourthousenewsSearch — Courthouse News Search. List Courthouse News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/courthousenews/search
func (c *Client) CourthousenewsSearch(ctx context.Context, params *CourthousenewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["courthousenews_search"], params.params(), options)
}

// CraigslistAd — Craigslist Ad. Read one Craigslist ad, including its price, location, posted time, description, and images. Credit cost: 100 credits per call.
//
// GET / POST /v2/craigslist/ad
func (c *Client) CraigslistAd(ctx context.Context, params *CraigslistAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["craigslist_ad"], params.params(), options)
}

// CraigslistSearch — Craigslist Search. List Craigslist ads on a city board. A keyword opens the New York for-sale board. A full Craigslist URL is used as given. Credit cost: 100 credits per call.
//
// GET / POST /v2/craigslist/search
func (c *Client) CraigslistSearch(ctx context.Context, params *CraigslistSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["craigslist_search"], params.params(), options)
}

// CrunchbaseCompanyInfo — Crunchbase Company Info. Convert URLs into detailed Crunchbase profiles for immediate company insights. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/company/info
func (c *Client) CrunchbaseCompanyInfo(ctx context.Context, params *CrunchbaseCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_company_info"], params.params(), options)
}

// CrunchbaseEvent — Crunchbase Event. Retrieve detailed Crunchbase event profiles with speakers, sponsors, exhibitors, and press timelines. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/event
func (c *Client) CrunchbaseEvent(ctx context.Context, params *CrunchbaseEventParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_event"], params.params(), options)
}

// CrunchbaseFundingRound — Crunchbase Funding Round. Retrieve full details of a specific Crunchbase funding round including investors and press timeline. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/funding_round
func (c *Client) CrunchbaseFundingRound(ctx context.Context, params *CrunchbaseFundingRoundParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_funding_round"], params.params(), options)
}

// CrunchbaseFundingRounds — Crunchbase Funding Rounds. Monitor funding history and financial milestones of companies with Crunchbase data. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/funding_rounds
func (c *Client) CrunchbaseFundingRounds(ctx context.Context, params *CrunchbaseFundingRoundsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_funding_rounds"], params.params(), options)
}

// CrunchbasePeopleInfo — Crunchbase People Info. Retrieve detailed Crunchbase profiles for individuals including career history, investments, and board positions. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/people/info
func (c *Client) CrunchbasePeopleInfo(ctx context.Context, params *CrunchbasePeopleInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_people_info"], params.params(), options)
}

// CrunchbaseSearch — Crunchbase Search. Search Crunchbase for companies and people by keyword and retrieve their profiles and Crunchbase identifiers. Credit cost: 200 credits per call.
//
// GET / POST /v2/crunchbase/search
func (c *Client) CrunchbaseSearch(ctx context.Context, params *CrunchbaseSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["crunchbase_search"], params.params(), options)
}

// CulturaProduct — Cultura Product. Read one Cultura product from its URL or SKU. You get price, EAN, seller, condition, and stock wording. Credit cost: 200 credits per call.
//
// GET / POST /v2/cultura/product
func (c *Client) CulturaProduct(ctx context.Context, params *CulturaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cultura_product"], params.params(), options)
}

// CulturaSearch — Cultura Search. Search Cultura by keyword and page through books, games, and culture products. Cards include title, price, availability, and the product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/cultura/search
func (c *Client) CulturaSearch(ctx context.Context, params *CulturaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cultura_search"], params.params(), options)
}

// CyberscoopArticle — CyberScoop Article. Read one CyberScoop story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cyberscoop/article
func (c *Client) CyberscoopArticle(ctx context.Context, params *CyberscoopArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cyberscoop_article"], params.params(), options)
}

// CyberscoopSearch — CyberScoop Search. List CyberScoop stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cyberscoop/search
func (c *Client) CyberscoopSearch(ctx context.Context, params *CyberscoopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cyberscoop_search"], params.params(), options)
}

// CybersecuritydiveArticle — Cybersecurity Dive Article. Read one Cybersecurity Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/cybersecuritydive/article
func (c *Client) CybersecuritydiveArticle(ctx context.Context, params *CybersecuritydiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cybersecuritydive_article"], params.params(), options)
}

// CybersecuritydiveSearch — Cybersecurity Dive Search. List Cybersecurity Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/cybersecuritydive/search
func (c *Client) CybersecuritydiveSearch(ctx context.Context, params *CybersecuritydiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["cybersecuritydive_search"], params.params(), options)
}

// DaftProperty — Daft Property. One daft.ie property. query is the full property URL, the url field from a search result. The object adds description, images, seller_phone, shortcode, and state to the search card. Credit cost: 100 credits per call.
//
// GET / POST /v2/daft/property
func (c *Client) DaftProperty(ctx context.Context, params *DaftPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["daft_property"], params.params(), options)
}

// DaftSearch — Daft Search. Property listings on daft.ie. query is a location slug such as ireland or dublin, or a full results URL. section is sale, rent, share, new, commercial_sale, or commercial_rent. page starts at 1. Credit cost: 100 credits per call.
//
// GET / POST /v2/daft/search
func (c *Client) DaftSearch(ctx context.Context, params *DaftSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["daft_search"], params.params(), options)
}

// DailydevPost — daily.dev Post. Fetch one public daily.dev post by URL, slug, or id. Credit cost: 100 credits per call.
//
// GET / POST /v2/dailydev/post
func (c *Client) DailydevPost(ctx context.Context, params *DailydevPostParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dailydev_post"], params.params(), options)
}

// DailydevSearch — daily.dev Search. Search public daily.dev posts by keyword or by a tag, source, or squad URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/dailydev/search
func (c *Client) DailydevSearch(ctx context.Context, params *DailydevSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dailydev_search"], params.params(), options)
}

// DailymaverickArticle — Daily Maverick Article. Read one Daily Maverick story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/dailymaverick/article
func (c *Client) DailymaverickArticle(ctx context.Context, params *DailymaverickArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dailymaverick_article"], params.params(), options)
}

// DailymaverickSearch — Daily Maverick Search. List Daily Maverick stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/dailymaverick/search
func (c *Client) DailymaverickSearch(ctx context.Context, params *DailymaverickSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dailymaverick_search"], params.params(), options)
}

// DarkreadingArticle — Dark Reading Article. Read one Dark Reading story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/darkreading/article
func (c *Client) DarkreadingArticle(ctx context.Context, params *DarkreadingArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["darkreading_article"], params.params(), options)
}

// DarkreadingSearch — Dark Reading Search. List Dark Reading stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/darkreading/search
func (c *Client) DarkreadingSearch(ctx context.Context, params *DarkreadingSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["darkreading_search"], params.params(), options)
}

// DartyProduct — Darty Product. Read one Darty product sheet from a product URL or a Darty product id. You get price, brand, availability, rating, and specifications. Credit cost: 200 credits per call.
//
// GET / POST /v2/darty/product
func (c *Client) DartyProduct(ctx context.Context, params *DartyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["darty_product"], params.params(), options)
}

// DartySearch — Darty Search. Search Darty by keyword or search URL and page through the listing. Each card has title, price, brand, seller, and product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/darty/search
func (c *Client) DartySearch(ctx context.Context, params *DartySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["darty_search"], params.params(), options)
}

// DatasetsLinkedinCompany — Dataset Linkedin Company. Query the LinkedIn company dataset with Elasticsearch Query DSL. Filter by name, domain, industry, headcount, and country. POST-only, 100 credits per row returned. Credit cost: 100 credits per row.
//
// POST /v2/datasets/linkedin/company
func (c *Client) DatasetsLinkedinCompany(ctx context.Context, params *DatasetsLinkedinCompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["datasets_linkedin_company"], params.params(), options)
}

// DbaAd — DBA Ad. One DBA classified. query is the full ad URL from a search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/dba/ad
func (c *Client) DbaAd(ctx context.Context, params *DbaAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dba_ad"], params.params(), options)
}

// DbaSearch — DBA Search. DBA classifieds search. query is a keyword such as cykel, or a results URL. page starts at 1. DBA Markedspladsen, the general classifieds marketplace. Vehicle sections under /mobility are not searched. Credit cost: 200 credits per call.
//
// GET / POST /v2/dba/search
func (c *Client) DbaSearch(ctx context.Context, params *DbaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dba_search"], params.params(), options)
}

// DeadlineArticle — Deadline Article. Read one Deadline story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/deadline/article
func (c *Client) DeadlineArticle(ctx context.Context, params *DeadlineArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["deadline_article"], params.params(), options)
}

// DeadlineSearch — Deadline Search. List Deadline stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/deadline/search
func (c *Client) DeadlineSearch(ctx context.Context, params *DeadlineSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["deadline_search"], params.params(), options)
}

// DealseekDeal — DealSeek Deal. Fetch one DealSeek deal as a flat object, with the current price and the date the offer stays valid when the page publishes it. Credit cost: 200 credits per call.
//
// GET / POST /v2/dealseek/deal
func (c *Client) DealseekDeal(ctx context.Context, params *DealseekDealParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dealseek_deal"], params.params(), options)
}

// DealseekSearch — DealSeek Search. List current DealSeek deals for a keyword or a listing URL, with the price printed on each card. Credit cost: 100 credits per call.
//
// GET / POST /v2/dealseek/search
func (c *Client) DealseekSearch(ctx context.Context, params *DealseekSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dealseek_search"], params.params(), options)
}

// DecathlonProduct — Decathlon Product. Read one Decathlon product from a product URL, a product path, or a keyword. A keyword uses the first search hit. Set region when the query does not already name the shop. Credit cost: 100 credits per call.
//
// GET / POST /v2/decathlon/product
func (c *Client) DecathlonProduct(ctx context.Context, params *DecathlonProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["decathlon_product"], params.params(), options)
}

// DecathlonSearch — Decathlon Search. Search a Decathlon shop with a keyword or a search URL. Choose the country with region, or let a full link pick the shop, then page through titles, prices, and product links. Credit cost: 100 credits per call.
//
// GET / POST /v2/decathlon/search
func (c *Client) DecathlonSearch(ctx context.Context, params *DecathlonSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["decathlon_search"], params.params(), options)
}

// DecryptArticle — Decrypt Article. Read one Decrypt story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/decrypt/article
func (c *Client) DecryptArticle(ctx context.Context, params *DecryptArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["decrypt_article"], params.params(), options)
}

// DecryptSearch — Decrypt Search. List Decrypt stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/decrypt/search
func (c *Client) DecryptSearch(ctx context.Context, params *DecryptSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["decrypt_search"], params.params(), options)
}

// DefensenewsArticle — Defense News Article. Read one Defense News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/defensenews/article
func (c *Client) DefensenewsArticle(ctx context.Context, params *DefensenewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["defensenews_article"], params.params(), options)
}

// DefensenewsSearch — Defense News Search. List Defense News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/defensenews/search
func (c *Client) DefensenewsSearch(ctx context.Context, params *DefensenewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["defensenews_search"], params.params(), options)
}

// DemocracynowArticle — Democracy Now Article. Read one Democracy Now story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/democracynow/article
func (c *Client) DemocracynowArticle(ctx context.Context, params *DemocracynowArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["democracynow_article"], params.params(), options)
}

// DemocracynowSearch — Democracy Now Search. List Democracy Now stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/democracynow/search
func (c *Client) DemocracynowSearch(ctx context.Context, params *DemocracynowSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["democracynow_search"], params.params(), options)
}

// DepopProduct — Depop Product. Read a Depop listing: price, condition, and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/depop/product
func (c *Client) DepopProduct(ctx context.Context, params *DepopProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["depop_product"], params.params(), options)
}

// DepopSearch — Depop Search. Search Depop listings. country selects the page location and the card currency. Credit cost: 100 credits per call.
//
// GET / POST /v2/depop/search
func (c *Client) DepopSearch(ctx context.Context, params *DepopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["depop_search"], params.params(), options)
}

// DespegarAd — Despegar Hotel Ad. One Despegar hotel from its detail URL. review_score and review_count come from the hotel record. Credit cost: 300 credits per call.
//
// GET / POST /v2/despegar/ad
func (c *Client) DespegarAd(ctx context.Context, params *DespegarAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["despegar_ad"], params.params(), options)
}

// DespegarFlightSearch — Despegar Flight Search. Route fares from Despegar. query is BUE-MAD, Buenos Aires - Madrid, or a flights URL such as https://www.despegar.com.ar/vuelos/bue/mad/. Dates are checked but do not change the route page. A URL in query is fetched as-is. Credit cost: 200 credits per call.
//
// GET / POST /v2/despegar/flight/search
func (c *Client) DespegarFlightSearch(ctx context.Context, params *DespegarFlightSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["despegar_flight_search"], params.params(), options)
}

// DespegarHotelRooms — Despegar Room Offers. Room offers for one Despegar hotel and one stay. query is the accommodations detail URL, or the numeric hotel id together with check_in, check_out, and adults. status is ok when rooms are returned and no_availability when Despegar marks th… Credit cost: 300 credits per call.
//
// GET / POST /v2/despegar/hotel/rooms
func (c *Client) DespegarHotelRooms(ctx context.Context, params *DespegarHotelRoomsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["despegar_hotel_rooms"], params.params(), options)
}

// DespegarLocationSearch — Despegar Location Search. Resolve a city, airport or hotel name, or a Despegar results URL, to a destination id. A results URL is reduced to the place id in the path, such as CIT_982. A detail URL that only contains a hotel number returns 400. return_page_source is… Credit cost: 100 credits per call.
//
// GET / POST /v2/despegar/location/search
func (c *Client) DespegarLocationSearch(ctx context.Context, params *DespegarLocationSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["despegar_location_search"], params.params(), options)
}

// DespegarSearch — Despegar Hotel Search. Search Despegar hotels by city name or by an accommodations URL. Dates are optional. If both are omitted, the stay is 3 nights starting 21 days from today. One date without the other, or a past date, returns 400. One call is one page of up… Credit cost: 200 credits per call.
//
// GET / POST /v2/despegar/search
func (c *Client) DespegarSearch(ctx context.Context, params *DespegarSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["despegar_search"], params.params(), options)
}

// DevhuntProduct — Devhunt Product. Fetch one DevHunt tool from its URL or slug. Credit cost: 100 credits per call.
//
// GET / POST /v2/devhunt/product
func (c *Client) DevhuntProduct(ctx context.Context, params *DevhuntProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["devhunt_product"], params.params(), options)
}

// DevhuntSearch — Devhunt Search. List DevHunt tools from the homepage, a category URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/devhunt/search
func (c *Client) DevhuntSearch(ctx context.Context, params *DevhuntSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["devhunt_search"], params.params(), options)
}

// DigikeyProduct — DigiKey Product. Get a DigiKey product page: part numbers, manufacturer, price tiers, stock, images, datasheet and specs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/digikey/product
func (c *Client) DigikeyProduct(ctx context.Context, params *DigikeyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["digikey_product"], params.params(), options)
}

// DigikeySearch — DigiKey Search. Search DigiKey country sites by keyword or result/filter URL. Returns category branches or product listings with pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/digikey/search
func (c *Client) DigikeySearch(ctx context.Context, params *DigikeySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["digikey_search"], params.params(), options)
}

// DiorProduct — Dior Product. Read a Dior product page. Credit cost: 200 credits per call.
//
// GET / POST /v2/dior/product
func (c *Client) DiorProduct(ctx context.Context, params *DiorProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["dior_product"], params.params(), options)
}

// DoajArticle — DOAJ Article. Fetch one DOAJ article by its id or by a doaj.org article URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/doaj/article
func (c *Client) DoajArticle(ctx context.Context, params *DoajArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["doaj_article"], params.params(), options)
}

// DoajJournal — DOAJ Journal. Fetch one DOAJ journal by ISSN, journal id, or a doaj.org toc URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/doaj/journal
func (c *Client) DoajJournal(ctx context.Context, params *DoajJournalParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["doaj_journal"], params.params(), options)
}

// DoajSearch — DOAJ Search. Search DOAJ articles or journals. kind is article (default) or journal. Article ids and journal ISSNs are the detail keys. Credit cost: 100 credits per call.
//
// GET / POST /v2/doaj/search
func (c *Client) DoajSearch(ctx context.Context, params *DoajSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["doaj_search"], params.params(), options)
}

// DomainDnsbl — Domain DNSBL. Check if a domain or IP address is listed in DNS-based blacklists (DNSBL), with detailed provider-level detection and category information. Credit cost: 100 credits per call.
//
// GET / POST /v2/domain/dnsbl
func (c *Client) DomainDnsbl(ctx context.Context, params *DomainDnsblParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["domain_dnsbl"], params.params(), options)
}

// DomainMalicious — Domain Malicious. Check if a domain or IP address has been flagged as malicious across multiple threat intelligence feeds, with source attribution. Credit cost: 100 credits per call.
//
// GET / POST /v2/domain/malicious
func (c *Client) DomainMalicious(ctx context.Context, params *DomainMaliciousParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["domain_malicious"], params.params(), options)
}

// DomainWhois — Domain Whois. Retrieve WHOIS registration data for any domain, including registration dates, registrar details, name servers, and contact information. Credit cost: 100 credits per call.
//
// GET / POST /v2/domain/whois
func (c *Client) DomainWhois(ctx context.Context, params *DomainWhoisParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["domain_whois"], params.params(), options)
}

// DomaincomauProperty — Domain.com.au Property. Read one Domain.com.au listing from its URL. The response is a flat object with price, address, agency, and photos. Credit cost: 200 credits per call.
//
// GET / POST /v2/domaincomau/property
func (c *Client) DomaincomauProperty(ctx context.Context, params *DomaincomauPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["domaincomau_property"], params.params(), options)
}

// DomaincomauSearch — Domain.com.au Search. Search Domain.com.au by suburb. mode is sale, rent, or sold. page starts at 1. Each card has a dollar price and a price label rebuilt from that amount. Credit cost: 200 credits per call.
//
// GET / POST /v2/domaincomau/search
func (c *Client) DomaincomauSearch(ctx context.Context, params *DomaincomauSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["domaincomau_search"], params.params(), options)
}

// DonedealAd — DoneDeal Ad. Read one DoneDeal ad, including its price, location, date, description, images, and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/donedeal/ad
func (c *Client) DonedealAd(ctx context.Context, params *DonedealAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["donedeal_ad"], params.params(), options)
}

// DonedealSearch — DoneDeal Search. List DoneDeal classifieds for a keyword or a search URL, with price, location, and the date the page publishes. Credit cost: 100 credits per call.
//
// GET / POST /v2/donedeal/search
func (c *Client) DonedealSearch(ctx context.Context, params *DonedealSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["donedeal_search"], params.params(), options)
}

// DuckduckgoSearch — DuckDuckGo Search. Query DuckDuckGo via API and retrieve structured organic results with region and language. Credit cost: 100 credits per call.
//
// GET / POST /v2/duckduckgo/search
func (c *Client) DuckduckgoSearch(ctx context.Context, params *DuckduckgoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["duckduckgo_search"], params.params(), options)
}

// E360Article — Yale Environment 360 Article. Read one Yale Environment 360 story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/e360/article
func (c *Client) E360Article(ctx context.Context, params *E360ArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["e360_article"], params.params(), options)
}

// E360Search — Yale Environment 360 Search. List Yale Environment 360 stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/e360/search
func (c *Client) E360Search(ctx context.Context, params *E360SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["e360_search"], params.params(), options)
}

// EbayProduct — eBay Product. eBay Product API: one listing on a supported eBay site, by URL or item id (300 credits). Credit cost: 300 credits per call.
//
// GET / POST /v2/ebay/product
func (c *Client) EbayProduct(ctx context.Context, params *EbayProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ebay_product"], params.params(), options)
}

// EbaySearch — eBay Search. eBay Search API: search listings on supported eBay sites. Returns price, seller, and pagination (300 credits). Credit cost: 300 credits per call.
//
// GET / POST /v2/ebay/search
func (c *Client) EbaySearch(ctx context.Context, params *EbaySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ebay_search"], params.params(), options)
}

// ElcorteinglesProduct — El Corte Inglés Product. El Corte Inglés Product API. Fetch a full product page from elcorteingles.es by URL or product id. Returns pricing, stock, images and identifiers via browser rendering. Credit cost: 300 credits per call.
//
// GET / POST /v2/elcorteingles/product
func (c *Client) ElcorteinglesProduct(ctx context.Context, params *ElcorteinglesProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elcorteingles_product"], params.params(), options)
}

// ElcorteinglesSearch — El Corte Inglés Search. El Corte Inglés Search API. Search product listings on elcorteingles.es by keyword or URL. Returns prices, brands, images and pagination via webunlocker. Credit cost: 300 credits per call.
//
// GET / POST /v2/elcorteingles/search
func (c *Client) ElcorteinglesSearch(ctx context.Context, params *ElcorteinglesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elcorteingles_search"], params.params(), options)
}

// EleclercProduct — E.Leclerc Product. Read one E.Leclerc product by EAN or product URL. Pass store_id for that store's drive and click-and-collect price. A store with no row for that EAN returns 404. Credit cost: 100 credits per call.
//
// GET / POST /v2/eleclerc/product
func (c *Client) EleclercProduct(ctx context.Context, params *EleclercProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eleclerc_product"], params.params(), options)
}

// EleclercSearch — E.Leclerc Search. Search E.Leclerc products by keyword, with pagination. store_id biases the list, and national offers stay mixed in. Compare one EAN across stores with the product endpoint. Credit cost: 100 credits per call.
//
// GET / POST /v2/eleclerc/search
func (c *Client) EleclercSearch(ctx context.Context, params *EleclercSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eleclerc_search"], params.params(), options)
}

// EleclercSuggest — E.Leclerc Suggest. Get instant product autocomplete suggestions from E.Leclerc for a given keyword or EAN. Credit cost: 100 credits per call.
//
// GET / POST /v2/eleclerc/suggest
func (c *Client) EleclercSuggest(ctx context.Context, params *EleclercSuggestParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eleclerc_suggest"], params.params(), options)
}

// ElectrekArticle — Electrek Article. Read one Electrek story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/electrek/article
func (c *Client) ElectrekArticle(ctx context.Context, params *ElectrekArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["electrek_article"], params.params(), options)
}

// ElectrekSearch — Electrek Search. List Electrek stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/electrek/search
func (c *Client) ElectrekSearch(ctx context.Context, params *ElectrekSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["electrek_search"], params.params(), options)
}

// ElkjopProduct — Elkjop Product. Product detail from Elgiganten Denmark, Elgiganten Sweden, or Elkjøp Norway. query is the full product URL. The price stays in DKK, SEK, or NOK. Credit cost: 100 credits per call.
//
// GET / POST /v2/elkjop/product
func (c *Client) ElkjopProduct(ctx context.Context, params *ElkjopProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elkjop_product"], params.params(), options)
}

// ElkjopSearch — Elkjop Search. Search Elgiganten Denmark, Elgiganten Sweden, or Elkjøp Norway. query is a product keyword such as hovedtelefoner, or a full search URL. region is dk, se, or no and defaults to dk. page starts at 1. Prices stay in DKK, SEK, or NOK. Credit cost: 100 credits per call.
//
// GET / POST /v2/elkjop/search
func (c *Client) ElkjopSearch(ctx context.Context, params *ElkjopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elkjop_search"], params.params(), options)
}

// ElkoProduct — Elko Product. One product on elko.is. query is the full product URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/elko/product
func (c *Client) ElkoProduct(ctx context.Context, params *ElkoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elko_product"], params.params(), options)
}

// ElkoSearch — Elko Search. Product search on elko.is. query is keywords such as iphone, or a full search URL. page starts at 1. Credit cost: 100 credits per call.
//
// GET / POST /v2/elko/search
func (c *Client) ElkoSearch(ctx context.Context, params *ElkoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elko_search"], params.params(), options)
}

// ElmundoArticle — El Mundo Article. Read one El Mundo story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/elmundo/article
func (c *Client) ElmundoArticle(ctx context.Context, params *ElmundoArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elmundo_article"], params.params(), options)
}

// ElmundoSearch — El Mundo Search. List El Mundo stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/elmundo/search
func (c *Client) ElmundoSearch(ctx context.Context, params *ElmundoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elmundo_search"], params.params(), options)
}

// ElpaisArticle — El País Article. Read one El País story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/elpais/article
func (c *Client) ElpaisArticle(ctx context.Context, params *ElpaisArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elpais_article"], params.params(), options)
}

// ElpaisSearch — El País Search. List El País stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/elpais/search
func (c *Client) ElpaisSearch(ctx context.Context, params *ElpaisSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["elpais_search"], params.params(), options)
}

// EmailAnalyzes — Email Analyzes. Analyze a domain to retrieve its email infrastructure. Microsoft 365 and Google Workspace domains, SPF records, and DNS configurations. Credit cost: 100 credits per call.
//
// GET / POST /v2/email/analyzes
func (c *Client) EmailAnalyzes(ctx context.Context, params *EmailAnalyzesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["email_analyzes"], params.params(), options)
}

// EmailFinder — Email Finder. Find verified professional email addresses by combining a person's full name with their company domain or company name. Credit cost: 100 credits per call.
//
// GET / POST /v2/email/finder
func (c *Client) EmailFinder(ctx context.Context, params *EmailFinderParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["email_finder"], params.params(), options)
}

// EmailVerify — Email Verify. Verify whether an email address is valid and deliverable, returning a clear status to prevent bounces and maintain list hygiene. Credit cost: 100 credits per call.
//
// GET / POST /v2/email/verify
func (c *Client) EmailVerify(ctx context.Context, params *EmailVerifyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["email_verify"], params.params(), options)
}

// EndclothingProduct — END. Clothing Product. Read an END. Clothing product, including the selling price shown on the page. Credit cost: 200 credits per call.
//
// GET / POST /v2/endclothing/product
func (c *Client) EndclothingProduct(ctx context.Context, params *EndclothingProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["endclothing_product"], params.params(), options)
}

// EndclothingSearch — END. Clothing Search. Search END. Clothing and return product cards with the shelf price. Credit cost: 200 credits per call.
//
// GET / POST /v2/endclothing/search
func (c *Client) EndclothingSearch(ctx context.Context, params *EndclothingSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["endclothing_search"], params.params(), options)
}

// EndpointsArticle — Endpoints News Article. Read one Endpoints News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/endpoints/article
func (c *Client) EndpointsArticle(ctx context.Context, params *EndpointsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["endpoints_article"], params.params(), options)
}

// EndpointsSearch — Endpoints News Search. List Endpoints News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/endpoints/search
func (c *Client) EndpointsSearch(ctx context.Context, params *EndpointsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["endpoints_search"], params.params(), options)
}

// EpicgamesProduct — Epic Games Product. Get an Epic Games Store game from its URL or slug, including the price shown on the page. Credit cost: 200 credits per call.
//
// GET / POST /v2/epicgames/product
func (c *Client) EpicgamesProduct(ctx context.Context, params *EpicgamesProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["epicgames_product"], params.params(), options)
}

// EpicgamesSearch — Epic Games Search. Search the Epic Games Store by keyword and return game cards with the price shown on the page. Credit cost: 200 credits per call.
//
// GET / POST /v2/epicgames/search
func (c *Client) EpicgamesSearch(ctx context.Context, params *EpicgamesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["epicgames_search"], params.params(), options)
}

// EtsyListing — Etsy Listing. Retrieve one Etsy listing by URL or listing id. Credit cost: 100 credits per call.
//
// GET / POST /v2/etsy/listing
func (c *Client) EtsyListing(ctx context.Context, params *EtsyListingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["etsy_listing"], params.params(), options)
}

// EtsySearch — Etsy Search. Search Etsy listings by keyword, search URL, or shop URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/etsy/search
func (c *Client) EtsySearch(ctx context.Context, params *EtsySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["etsy_search"], params.params(), options)
}

// EurogamerArticle — Eurogamer Article. Read one Eurogamer story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/eurogamer/article
func (c *Client) EurogamerArticle(ctx context.Context, params *EurogamerArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eurogamer_article"], params.params(), options)
}

// EurogamerSearch — Eurogamer Search. List Eurogamer stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/eurogamer/search
func (c *Client) EurogamerSearch(ctx context.Context, params *EurogamerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eurogamer_search"], params.params(), options)
}

// EuronewsArticle — Euronews Article. Read one Euronews story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/euronews/article
func (c *Client) EuronewsArticle(ctx context.Context, params *EuronewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["euronews_article"], params.params(), options)
}

// EuronewsSearch — Euronews Search. List Euronews stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/euronews/search
func (c *Client) EuronewsSearch(ctx context.Context, params *EuronewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["euronews_search"], params.params(), options)
}

// EuropagesCompany — Europages Company. Europages company profile with address, supplier type and the products listed on the page (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/europages/company
func (c *Client) EuropagesCompany(ctx context.Context, params *EuropagesCompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["europages_company"], params.params(), options)
}

// EuropagesSearch — Europages Search. Search Europages suppliers by keyword or category URL. Returns company cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/europages/search
func (c *Client) EuropagesSearch(ctx context.Context, params *EuropagesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["europages_search"], params.params(), options)
}

// EventbriteEvent — Eventbrite Event. Get one Eventbrite event by detail URL or numeric id: venue, organizer, schedule, and description (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/eventbrite/event
func (c *Client) EventbriteEvent(ctx context.Context, params *EventbriteEventParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eventbrite_event"], params.params(), options)
}

// EventbriteSearch — Eventbrite Search. Search Eventbrite events by keyword or paste a city/category URL. Returns event cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/eventbrite/search
func (c *Client) EventbriteSearch(ctx context.Context, params *EventbriteSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["eventbrite_search"], params.params(), options)
}

// ExpediaAd — Expedia Ad. Fetch one Expedia hotel from its information URL: name, postal address, and amenity groups. Credit cost: 200 credits per call.
//
// GET / POST /v2/expedia/ad
func (c *Client) ExpediaAd(ctx context.Context, params *ExpediaAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["expedia_ad"], params.params(), options)
}

// ExpediaFlight — Expedia Flight. Search Expedia flights by airport route and dates, or by a flight search URL. Each offer includes the airline, times, stops, and displayed price. Credit cost: 200 credits per call.
//
// GET / POST /v2/expedia/flight
func (c *Client) ExpediaFlight(ctx context.Context, params *ExpediaFlightParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["expedia_flight"], params.params(), options)
}

// ExpediaSearch — Expedia Search. Execute a hotel search on Expedia using a direct search URL and receive structured hotel listings with prices, ratings, and availability. Credit cost: 200 credits per call.
//
// GET / POST /v2/expedia/search
func (c *Client) ExpediaSearch(ctx context.Context, params *ExpediaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["expedia_search"], params.params(), options)
}

// FashionphileProduct — Fashionphile Product. Load one Fashionphile product from a handle or a product URL. Keywords and search URLs belong on the search endpoint. Credit cost: 100 credits per call.
//
// GET / POST /v2/fashionphile/product
func (c *Client) FashionphileProduct(ctx context.Context, params *FashionphileProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fashionphile_product"], params.params(), options)
}

// FashionphileSearch — Fashionphile Search. Search Fashionphile by keywords, a search URL, a collection URL, or a products.json URL. A product handle or product URL belongs on the product endpoint. Credit cost: 100 credits per call.
//
// GET / POST /v2/fashionphile/search
func (c *Client) FashionphileSearch(ctx context.Context, params *FashionphileSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fashionphile_search"], params.params(), options)
}

// FastcompanyArticle — Fast Company Article. Read one Fast Company story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/fastcompany/article
func (c *Client) FastcompanyArticle(ctx context.Context, params *FastcompanyArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fastcompany_article"], params.params(), options)
}

// FastcompanySearch — Fast Company Search. List Fast Company stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/fastcompany/search
func (c *Client) FastcompanySearch(ctx context.Context, params *FastcompanySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fastcompany_search"], params.params(), options)
}

// FazArticle — Frankfurter Allgemeine Article. Read one Frankfurter Allgemeine story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/faz/article
func (c *Client) FazArticle(ctx context.Context, params *FazArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["faz_article"], params.params(), options)
}

// FazSearch — Frankfurter Allgemeine Search. List Frankfurter Allgemeine stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/faz/search
func (c *Client) FazSearch(ctx context.Context, params *FazSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["faz_search"], params.params(), options)
}

// FazierProduct — Fazier Product. Get one Fazier launch, including its pitch, makers, and product URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/fazier/product
func (c *Client) FazierProduct(ctx context.Context, params *FazierProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fazier_product"], params.params(), options)
}

// FazierSearch — Fazier Search. List Fazier product launches for a day, a week, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/fazier/search
func (c *Client) FazierSearch(ctx context.Context, params *FazierSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fazier_search"], params.params(), options)
}

// Feedback — Send feedback. Tell the Piloterr team about a problem or a need you met with this API: an error, wrong or missing data, docs that do not match the API, friction, or a missing feature. Credit cost: 0 credits per call (free of charge), and it does not count against your key's quotas. The team reads every report. Give `endpoint` and `request_id` when you have them, and leave secrets out. Sending the same report again adds an occurrence.
//
// POST /v2/feedback
func (c *Client) Feedback(ctx context.Context, params *FeedbackParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["feedback"], params.params(), options)
}

// FiercepharmaArticle — Fierce Pharma Article. Read one Fierce Pharma story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/fiercepharma/article
func (c *Client) FiercepharmaArticle(ctx context.Context, params *FiercepharmaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fiercepharma_article"], params.params(), options)
}

// FiercepharmaSearch — Fierce Pharma Search. List Fierce Pharma stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/fiercepharma/search
func (c *Client) FiercepharmaSearch(ctx context.Context, params *FiercepharmaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fiercepharma_search"], params.params(), options)
}

// FinderChewyProducts — Chewy Products Finder. Find Chewy product URLs by product name, ID, or any combination of filters to use in product detail and rendering API calls. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/chewy-products
func (c *Client) FinderChewyProducts(ctx context.Context, params *FinderChewyProductsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_chewy_products"], params.params(), options)
}

// FinderEleclercStores — Eleclerc Stores Finder. Search Eleclerc stores by name or city to retrieve contact details, opening hours, and geolocation. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/eleclerc-stores
func (c *Client) FinderEleclercStores(ctx context.Context, params *FinderEleclercStoresParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_eleclerc_stores"], params.params(), options)
}

// FinderGoogleCountries — Google Countries Finder. Search the list of Google-supported countries by name or country code to use in Google Search API requests. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/google-countries
func (c *Client) FinderGoogleCountries(ctx context.Context, params *FinderGoogleCountriesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_google_countries"], params.params(), options)
}

// FinderGoogleLanguages — Google Languages Finder. Search the list of Google-supported languages by name to retrieve language codes for use in Google Search API requests. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/google-languages
func (c *Client) FinderGoogleLanguages(ctx context.Context, params *FinderGoogleLanguagesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_google_languages"], params.params(), options)
}

// FinderGoogleLocations — Google Locations Finder. Search Google-supported locations by name to retrieve location IDs and GPS coordinates for geo-targeted search API calls. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/google-locations
func (c *Client) FinderGoogleLocations(ctx context.Context, params *FinderGoogleLocationsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_google_locations"], params.params(), options)
}

// FinderLeroymerlinProducts — Leroy Merlin Products Finder. Find Leroy Merlin product URLs by product name, ID, or any combination of filters to use in product detail and rendering API calls. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/leroymerlin-products
func (c *Client) FinderLeroymerlinProducts(ctx context.Context, params *FinderLeroymerlinProductsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_leroymerlin_products"], params.params(), options)
}

// FinderLeroymerlinStores — Leroy Merlin Stores Finder. Search Leroy Merlin stores by name, city or postal code to retrieve their store ID, slug, address and store locator URL. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/leroymerlin-stores
func (c *Client) FinderLeroymerlinStores(ctx context.Context, params *FinderLeroymerlinStoresParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_leroymerlin_stores"], params.params(), options)
}

// FinderLinkedinIndustries — LinkedIn Industries Finder. Search LinkedIn industry taxonomy to retrieve industry IDs and hierarchies for use in LinkedIn API calls and data enrichment. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/linkedin-industries
func (c *Client) FinderLinkedinIndustries(ctx context.Context, params *FinderLinkedinIndustriesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_linkedin_industries"], params.params(), options)
}

// FinderMrbricolageStores — Mr.Bricolage Stores Finder. Search Mr.Bricolage stores by name, city or postal code to retrieve their store ID, slug, contact information and geolocation. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/finder/mrbricolage-stores
func (c *Client) FinderMrbricolageStores(ctx context.Context, params *FinderMrbricolageStoresParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finder_mrbricolage_stores"], params.params(), options)
}

// FinnAd — FINN Torget Ad. One FINN Torget classified. query is the full ad URL from a search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/finn/ad
func (c *Client) FinnAd(ctx context.Context, params *FinnAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finn_ad"], params.params(), options)
}

// FinnSearch — FINN Torget Search. FINN Torget classifieds search. query is a keyword such as sykkel, or a results URL. page starts at 1. FINN Torget only, the marketplace of private ads at /recommerce/forsale. FINN Bil, jobs, and real estate are not searched. Credit cost: 200 credits per call.
//
// GET / POST /v2/finn/search
func (c *Client) FinnSearch(ctx context.Context, params *FinnSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["finn_search"], params.params(), options)
}

// FiverrProfileInfo — Fiverr Profile Info. Extract complete public profile data from any Fiverr seller, including gigs, ratings, reviews, skills, portfolio, and consultation pricing. Credit cost: 200 credits per call.
//
// GET / POST /v2/fiverr/profile/info
func (c *Client) FiverrProfileInfo(ctx context.Context, params *FiverrProfileInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fiverr_profile_info"], params.params(), options)
}

// FiverrSearch — Fiverr Search. Search Fiverr gigs using a direct search URL and receive paginated listings with seller information, gig titles, images, and seller levels. Credit cost: 100 credits per call.
//
// GET / POST /v2/fiverr/search
func (c *Client) FiverrSearch(ctx context.Context, params *FiverrSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fiverr_search"], params.params(), options)
}

// FlipkartProduct — Flipkart Product. Read one Flipkart product page, including price, highlights, and reviews. Credit cost: 100 credits per call.
//
// GET / POST /v2/flipkart/product
func (c *Client) FlipkartProduct(ctx context.Context, params *FlipkartProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["flipkart_product"], params.params(), options)
}

// FlipkartSearch — Flipkart Search. List Flipkart products from a keyword or a search URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/flipkart/search
func (c *Client) FlipkartSearch(ctx context.Context, params *FlipkartSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["flipkart_search"], params.params(), options)
}

// FnacProduct — Fnac Product. Read one Fnac product from its URL or product id. You get the price, brand, EAN, seller, and rating. Credit cost: 200 credits per call.
//
// GET / POST /v2/fnac/product
func (c *Client) FnacProduct(ctx context.Context, params *FnacProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fnac_product"], params.params(), options)
}

// FnacSearch — Fnac Search. Search Fnac for a keyword or a SearchResult URL. Each card has the product id, name, price, seller, and stock. Credit cost: 200 credits per call.
//
// GET / POST /v2/fnac/search
func (c *Client) FnacSearch(ctx context.Context, params *FnacSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fnac_search"], params.params(), options)
}

// FolhaArticle — Folha de S.Paulo Article. Read one Folha de S.Paulo story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/folha/article
func (c *Client) FolhaArticle(ctx context.Context, params *FolhaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["folha_article"], params.params(), options)
}

// FolhaSearch — Folha de S.Paulo Search. List Folha de S.Paulo stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/folha/search
func (c *Client) FolhaSearch(ctx context.Context, params *FolhaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["folha_search"], params.params(), options)
}

// ForbesArticle — Forbes Article. Read one Forbes story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/forbes/article
func (c *Client) ForbesArticle(ctx context.Context, params *ForbesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["forbes_article"], params.params(), options)
}

// ForbesSearch — Forbes Search. List Forbes stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/forbes/search
func (c *Client) ForbesSearch(ctx context.Context, params *ForbesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["forbes_search"], params.params(), options)
}

// ForeignpolicyArticle — Foreign Policy Article. Read one Foreign Policy story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/foreignpolicy/article
func (c *Client) ForeignpolicyArticle(ctx context.Context, params *ForeignpolicyArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["foreignpolicy_article"], params.params(), options)
}

// ForeignpolicySearch — Foreign Policy Search. List Foreign Policy stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/foreignpolicy/search
func (c *Client) ForeignpolicySearch(ctx context.Context, params *ForeignpolicySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["foreignpolicy_search"], params.params(), options)
}

// Forever21Product — Forever 21 Product. Read a Forever 21 product by handle or URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/forever21/product
func (c *Client) Forever21Product(ctx context.Context, params *Forever21ProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["forever21_product"], params.params(), options)
}

// FortuneArticle — Fortune Article. Read one Fortune story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/fortune/article
func (c *Client) FortuneArticle(ctx context.Context, params *FortuneArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fortune_article"], params.params(), options)
}

// FortuneSearch — Fortune Search. List Fortune stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/fortune/search
func (c *Client) FortuneSearch(ctx context.Context, params *FortuneSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fortune_search"], params.params(), options)
}

// FotocasaAd — Fotocasa Property Ad. Get a full Fotocasa listing by URL: price, features, coordinates, energy certificate, images, and agency (browser rendering, 200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/fotocasa/ad
func (c *Client) FotocasaAd(ctx context.Context, params *FotocasaAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fotocasa_ad"], params.params(), options)
}

// FotocasaSearch — Fotocasa Property Search. Search Fotocasa listings by city or search URL. Returns prices, rooms, area, coordinates, and agency data via browser rendering (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/fotocasa/search
func (c *Client) FotocasaSearch(ctx context.Context, params *FotocasaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fotocasa_search"], params.params(), options)
}

// FoxnewsArticle — Fox News Article. Read one Fox News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/foxnews/article
func (c *Client) FoxnewsArticle(ctx context.Context, params *FoxnewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["foxnews_article"], params.params(), options)
}

// FoxnewsSearch — Fox News Search. List Fox News stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/foxnews/search
func (c *Client) FoxnewsSearch(ctx context.Context, params *FoxnewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["foxnews_search"], params.params(), options)
}

// France24Article — France 24 Article. Read one France 24 story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/france24/article
func (c *Client) France24Article(ctx context.Context, params *France24ArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["france24_article"], params.params(), options)
}

// France24Search — France 24 Search. List France 24 stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/france24/search
func (c *Client) France24Search(ctx context.Context, params *France24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["france24_search"], params.params(), options)
}

// FranceinfoArticle — France Info Article. Read one France Info story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/franceinfo/article
func (c *Client) FranceinfoArticle(ctx context.Context, params *FranceinfoArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["franceinfo_article"], params.params(), options)
}

// FranceinfoSearch — France Info Search. List France Info stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/franceinfo/search
func (c *Client) FranceinfoSearch(ctx context.Context, params *FranceinfoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["franceinfo_search"], params.params(), options)
}

// FranchisedirectFranchise — Franchise Direct Franchise. Read one Franchise Direct profile: cash requirement, franchise fee, investment range, and training. Credit cost: 100 credits per call.
//
// GET / POST /v2/franchisedirect/franchise
func (c *Client) FranchisedirectFranchise(ctx context.Context, params *FranchisedirectFranchiseParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["franchisedirect_franchise"], params.params(), options)
}

// FranchisedirectSearch — Franchise Direct Search. Search Franchise Direct listings by keyword or listing URL. Each card includes a USD cash figure and a numeric minimum. Credit cost: 100 credits per call.
//
// GET / POST /v2/franchisedirect/search
func (c *Client) FranchisedirectSearch(ctx context.Context, params *FranchisedirectSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["franchisedirect_search"], params.params(), options)
}

// FreightwavesArticle — FreightWaves Article. Read one FreightWaves story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/freightwaves/article
func (c *Client) FreightwavesArticle(ctx context.Context, params *FreightwavesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["freightwaves_article"], params.params(), options)
}

// FreightwavesSearch — FreightWaves Search. List FreightWaves stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/freightwaves/search
func (c *Client) FreightwavesSearch(ctx context.Context, params *FreightwavesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["freightwaves_search"], params.params(), options)
}

// FressnapfProduct — Fressnapf Product. Read a Fressnapf Germany product sheet from its URL. Returns sku, GTIN, euro price, unit price, and pack variants. Credit cost: 100 credits per call.
//
// GET / POST /v2/fressnapf/product
func (c *Client) FressnapfProduct(ctx context.Context, params *FressnapfProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fressnapf_product"], params.params(), options)
}

// FressnapfSearch — Fressnapf Search. Search Fressnapf Germany by keyword or category URL. Returns product cards with euro prices and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/fressnapf/search
func (c *Client) FressnapfSearch(ctx context.Context, params *FressnapfSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fressnapf_search"], params.params(), options)
}

// FromjapanAuction — From Japan Auction. Retrieve one From Japan Yahoo auction, including the yen price, photos, and the translated title for the selected language. Credit cost: 100 credits per call.
//
// GET / POST /v2/fromjapan/auction
func (c *Client) FromjapanAuction(ctx context.Context, params *FromjapanAuctionParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fromjapan_auction"], params.params(), options)
}

// FromjapanSearch — From Japan Search. Search From Japan across Yahoo auctions and Japanese shops, and return titles, yen prices, and the language of the storefront. Credit cost: 100 credits per call.
//
// GET / POST /v2/fromjapan/search
func (c *Client) FromjapanSearch(ctx context.Context, params *FromjapanSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["fromjapan_search"], params.params(), options)
}

// FundaProperty — Funda Property. Read one Funda listing from its URL. You get the asking price, living area, and the feature groups. Credit cost: 200 credits per call.
//
// GET / POST /v2/funda/property
func (c *Client) FundaProperty(ctx context.Context, params *FundaPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["funda_property"], params.params(), options)
}

// FundaSearch — Funda Search. Search Funda by place. Set offering to koop for sale or huur for rent, then page the listings. Credit cost: 200 credits per call.
//
// GET / POST /v2/funda/search
func (c *Client) FundaSearch(ctx context.Context, params *FundaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["funda_search"], params.params(), options)
}

// G2ProductInfo — G2 Product Info. Read a G2 product reviews page: rating, pricing, categories, alternatives, screenshots, and the reviews shown on the page. Credit cost: 200 credits per call.
//
// GET / POST /v2/g2/product/info
func (c *Client) G2ProductInfo(ctx context.Context, params *G2ProductInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["g2_product_info"], params.params(), options)
}

// GamekultArticle — Gamekult Article. Read one Gamekult story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/gamekult/article
func (c *Client) GamekultArticle(ctx context.Context, params *GamekultArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gamekult_article"], params.params(), options)
}

// GamekultSearch — Gamekult Search. List Gamekult stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/gamekult/search
func (c *Client) GamekultSearch(ctx context.Context, params *GamekultSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gamekult_search"], params.params(), options)
}

// GithubUserInfo — GitHub User Info. Retrieve public GitHub user profile data including bio, company, location, follower count, repositories, and associated email addresses. Credit cost: 100 credits per call.
//
// GET / POST /v2/github/user/info
func (c *Client) GithubUserInfo(ctx context.Context, params *GithubUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["github_user_info"], params.params(), options)
}

// GlassdoorCompanyInfo — Glassdoor Company Info. Get one Glassdoor company profile by URL or employer id (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/glassdoor/company/info
func (c *Client) GlassdoorCompanyInfo(ctx context.Context, params *GlassdoorCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["glassdoor_company_info"], params.params(), options)
}

// GlassdoorCompanySearch — Glassdoor Company Search. Search Glassdoor employers by keyword across country sites (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/glassdoor/company/search
func (c *Client) GlassdoorCompanySearch(ctx context.Context, params *GlassdoorCompanySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["glassdoor_company_search"], params.params(), options)
}

// GlassdoorJobInfo — Glassdoor Job Info. Get one Glassdoor job listing by URL or jl id. Credit cost: 300 credits per call.
//
// GET / POST /v2/glassdoor/job/info
func (c *Client) GlassdoorJobInfo(ctx context.Context, params *GlassdoorJobInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["glassdoor_job_info"], params.params(), options)
}

// GlassdoorJobSearch — Glassdoor Job Search. Search Glassdoor jobs by keyword or SEO URL, with domain and filters (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/glassdoor/job/search
func (c *Client) GlassdoorJobSearch(ctx context.Context, params *GlassdoorJobSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["glassdoor_job_search"], params.params(), options)
}

// GlobeandmailArticle — The Globe and Mail Article. Read one The Globe and Mail story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/globeandmail/article
func (c *Client) GlobeandmailArticle(ctx context.Context, params *GlobeandmailArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["globeandmail_article"], params.params(), options)
}

// GlobeandmailSearch — The Globe and Mail Search. List The Globe and Mail stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/globeandmail/search
func (c *Client) GlobeandmailSearch(ctx context.Context, params *GlobeandmailSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["globeandmail_search"], params.params(), options)
}

// GlobestArticle — GlobeSt Article. Read one GlobeSt story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/globest/article
func (c *Client) GlobestArticle(ctx context.Context, params *GlobestArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["globest_article"], params.params(), options)
}

// GlobestSearch — GlobeSt Search. List GlobeSt stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/globest/search
func (c *Client) GlobestSearch(ctx context.Context, params *GlobestSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["globest_search"], params.params(), options)
}

// GoatPrices — GOAT Prices. Read GOAT size prices for US, France, or the UK. Credit cost: 100 credits per call.
//
// GET / POST /v2/goat/prices
func (c *Client) GoatPrices(ctx context.Context, params *GoatPricesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goat_prices"], params.params(), options)
}

// GoatProduct — GOAT Product. Read a GOAT product. Credit cost: 100 credits per call.
//
// GET / POST /v2/goat/product
func (c *Client) GoatProduct(ctx context.Context, params *GoatProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goat_product"], params.params(), options)
}

// GoatSearch — GOAT Search. Search GOAT products. Credit cost: 100 credits per call.
//
// GET / POST /v2/goat/search
func (c *Client) GoatSearch(ctx context.Context, params *GoatSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goat_search"], params.params(), options)
}

// GoatTrends — GOAT Trends. List trending GOAT products. Credit cost: 100 credits per call.
//
// GET / POST /v2/goat/trends
func (c *Client) GoatTrends(ctx context.Context, params *GoatTrendsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goat_trends"], params.params(), options)
}

// GoodreadsBook — Goodreads Book. Read one Goodreads book by the numeric id from search, such as 44767458 for Dune. Credit cost: 200 credits per call.
//
// GET / POST /v2/goodreads/book
func (c *Client) GoodreadsBook(ctx context.Context, params *GoodreadsBookParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goodreads_book"], params.params(), options)
}

// GoodreadsSearch — Goodreads Search. Search Goodreads books by keyword. pagination.next is a Goodreads search URL for the following page. Credit cost: 200 credits per call.
//
// GET / POST /v2/goodreads/search
func (c *Client) GoodreadsSearch(ctx context.Context, params *GoodreadsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["goodreads_search"], params.params(), options)
}

// GoogleImages — Google Images. Google Images Scraper API – bringing the power of visual search to your fingertips. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/images
func (c *Client) GoogleImages(ctx context.Context, params *GoogleImagesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_images"], params.params(), options)
}

// GoogleJobs — Google Jobs. Extract job listings from Google Careers for enhanced recruitment and market analysis. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/jobs
func (c *Client) GoogleJobs(ctx context.Context, params *GoogleJobsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_jobs"], params.params(), options)
}

// GoogleMaps — Google Maps. Extract comprehensive company data from Google Maps for enhanced business insights. Credit cost: 300 credits per call.
//
// GET / POST /v2/google/maps
func (c *Client) GoogleMaps(ctx context.Context, params *GoogleMapsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_maps"], params.params(), options)
}

// GoogleNews — Google News. Extract real-time news articles from Google News with advanced filtering by topic, location, language, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/news
func (c *Client) GoogleNews(ctx context.Context, params *GoogleNewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_news"], params.params(), options)
}

// GoogleSearch — Google Search. Scrape real-time Google search results with organic listings, knowledge graph, related searches, and advanced filters. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/search
func (c *Client) GoogleSearch(ctx context.Context, params *GoogleSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_search"], params.params(), options)
}

// GoogleSearchAI — Google AI Mode. Scrape real-time Google AI Mode answers: text_blocks, references, and shopping_results. Credit cost: 300 credits per call.
//
// GET / POST /v2/google/search/ai
func (c *Client) GoogleSearchAI(ctx context.Context, params *GoogleSearchAIParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_search_ai"], params.params(), options)
}

// GoogleSearchAutocomplete — Google Search Autocomplete. Retrieve real-time Google Search autocomplete suggestions for any query, with support for language and country localization. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/search/autocomplete
func (c *Client) GoogleSearchAutocomplete(ctx context.Context, params *GoogleSearchAutocompleteParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_search_autocomplete"], params.params(), options)
}

// GoogleShopping — Google Shopping. Search Google Shopping and retrieve structured product listings with prices, ratings, merchants, and product IDs. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/shopping
func (c *Client) GoogleShopping(ctx context.Context, params *GoogleShoppingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_shopping"], params.params(), options)
}

// GoogleVideos — Google Videos. Scrape video results from Google Videos search including YouTube, Reddit, and other video platforms, with location and language support. Credit cost: 100 credits per call.
//
// GET / POST /v2/google/videos
func (c *Client) GoogleVideos(ctx context.Context, params *GoogleVideosParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["google_videos"], params.params(), options)
}

// GoogleadstransparencyAd — Google Ads Transparency Ad. Get one Google Ads Transparency creative by URL: dates, impressions, platforms, regions, and the text read from the preview image (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/googleadstransparency/ad
func (c *Client) GoogleadstransparencyAd(ctx context.Context, params *GoogleadstransparencyAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["googleadstransparency_ad"], params.params(), options)
}

// GoogleadstransparencySearch — Google Ads Transparency Search. Search the Google Ads Transparency Center by domain, advertiser, region, format, platform, and date. Returns creative cards and pagination (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/googleadstransparency/search
func (c *Client) GoogleadstransparencySearch(ctx context.Context, params *GoogleadstransparencySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["googleadstransparency_search"], params.params(), options)
}

// GraingerProduct — Grainger Product. Get a Grainger US or Canada product page: SKU, brand, price, images, description and specs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/grainger/product
func (c *Client) GraingerProduct(ctx context.Context, params *GraingerProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grainger_product"], params.params(), options)
}

// GraingerSearch — Grainger Search. Search Grainger US or Canada by keyword, category URL or SKU. Returns product listings, category branches and suggestions via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/grainger/search
func (c *Client) GraingerSearch(ctx context.Context, params *GraingerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grainger_search"], params.params(), options)
}

// GreenhouseJob — Greenhouse Job. Fetch one Greenhouse job by board/id, such as discord/8806482002, or by a job-boards.greenhouse.io job URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/greenhouse/job
func (c *Client) GreenhouseJob(ctx context.Context, params *GreenhouseJobParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["greenhouse_job"], params.params(), options)
}

// GreenhouseSearch — Greenhouse Search. List jobs on a Greenhouse board. query is the board token, such as discord. keyword filters title and location. Credit cost: 100 credits per call.
//
// GET / POST /v2/greenhouse/search
func (c *Client) GreenhouseSearch(ctx context.Context, params *GreenhouseSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["greenhouse_search"], params.params(), options)
}

// GristArticle — Grist Article. Read one Grist story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/grist/article
func (c *Client) GristArticle(ctx context.Context, params *GristArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grist_article"], params.params(), options)
}

// GristSearch — Grist Search. List Grist stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/grist/search
func (c *Client) GristSearch(ctx context.Context, params *GristSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grist_search"], params.params(), options)
}

// GrocerydiveArticle — Grocery Dive Article. Read one Grocery Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/grocerydive/article
func (c *Client) GrocerydiveArticle(ctx context.Context, params *GrocerydiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grocerydive_article"], params.params(), options)
}

// GrocerydiveSearch — Grocery Dive Search. List Grocery Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/grocerydive/search
func (c *Client) GrocerydiveSearch(ctx context.Context, params *GrocerydiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["grocerydive_search"], params.params(), options)
}

// GsaelibraryContract — GSA eLibrary Contract. Read one GSA eLibrary contractor record from the contract URL returned by search. Credit cost: 100 credits per call.
//
// GET / POST /v2/gsaelibrary/contract
func (c *Client) GsaelibraryContract(ctx context.Context, params *GsaelibraryContractParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gsaelibrary_contract"], params.params(), options)
}

// GsaelibrarySearch — GSA eLibrary Search. Search GSA eLibrary for schedule, SIN, and contract rows by keyword or by a full search URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/gsaelibrary/search
func (c *Client) GsaelibrarySearch(ctx context.Context, params *GsaelibrarySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gsaelibrary_search"], params.params(), options)
}

// GuloggratisAd — Guloggratis Ad. One Guloggratis classified. query is the full ad URL from a search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/guloggratis/ad
func (c *Client) GuloggratisAd(ctx context.Context, params *GuloggratisAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["guloggratis_ad"], params.params(), options)
}

// GuloggratisSearch — Guloggratis Search. Guloggratis classifieds search. query is a keyword such as cykel, or a results URL. page starts at 1. Guloggratis, the Danish classifieds board. A keyword opens /s/q-{keyword}/. Credit cost: 100 credits per call.
//
// GET / POST /v2/guloggratis/search
func (c *Client) GuloggratisSearch(ctx context.Context, params *GuloggratisSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["guloggratis_search"], params.params(), options)
}

// GumtreeAd — Gumtree Ad. Read one Gumtree ad, including price, location, condition, and the published time. Credit cost: 200 credits per call.
//
// GET / POST /v2/gumtree/ad
func (c *Client) GumtreeAd(ctx context.Context, params *GumtreeAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gumtree_ad"], params.params(), options)
}

// GumtreeSearch — Gumtree Search. List Gumtree classifieds for a keyword or a search URL, with price and location. Credit cost: 200 credits per call.
//
// GET / POST /v2/gumtree/search
func (c *Client) GumtreeSearch(ctx context.Context, params *GumtreeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["gumtree_search"], params.params(), options)
}

// HaaretzArticle — Haaretz Article. Read one Haaretz story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/haaretz/article
func (c *Client) HaaretzArticle(ctx context.Context, params *HaaretzArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["haaretz_article"], params.params(), options)
}

// HaaretzSearch — Haaretz Search. List Haaretz stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/haaretz/search
func (c *Client) HaaretzSearch(ctx context.Context, params *HaaretzSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["haaretz_search"], params.params(), options)
}

// HackernewsItem — Hacker News Item. Fetch one Hacker News story or comment by numeric id or item URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/hackernews/item
func (c *Client) HackernewsItem(ctx context.Context, params *HackernewsItemParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hackernews_item"], params.params(), options)
}

// HackernewsSearch — Hacker News Search. Search Hacker News stories by keyword, or read the front page at news.ycombinator.com. Credit cost: 100 credits per call.
//
// GET / POST /v2/hackernews/search
func (c *Client) HackernewsSearch(ctx context.Context, params *HackernewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hackernews_search"], params.params(), options)
}

// HackernewsUser — Hacker News User. Fetch one Hacker News profile by username or profile URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/hackernews/user
func (c *Client) HackernewsUser(ctx context.Context, params *HackernewsUserParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hackernews_user"], params.params(), options)
}

// HealthcarediveArticle — Healthcare Dive Article. Read one Healthcare Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/healthcaredive/article
func (c *Client) HealthcarediveArticle(ctx context.Context, params *HealthcarediveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["healthcaredive_article"], params.params(), options)
}

// HealthcarediveSearch — Healthcare Dive Search. List Healthcare Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/healthcaredive/search
func (c *Client) HealthcarediveSearch(ctx context.Context, params *HealthcarediveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["healthcaredive_search"], params.params(), options)
}

// HermesProduct — Hermès Product. Read a Hermès product page. Credit cost: 100 credits per call.
//
// GET / POST /v2/hermes/product
func (c *Client) HermesProduct(ctx context.Context, params *HermesProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hermes_product"], params.params(), options)
}

// HindustantimesArticle — Hindustan Times Article. Read one Hindustan Times story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/hindustantimes/article
func (c *Client) HindustantimesArticle(ctx context.Context, params *HindustantimesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hindustantimes_article"], params.params(), options)
}

// HindustantimesSearch — Hindustan Times Search. List Hindustan Times stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/hindustantimes/search
func (c *Client) HindustantimesSearch(ctx context.Context, params *HindustantimesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hindustantimes_search"], params.params(), options)
}

// HmProduct — H&M Product. Read an H&M product, including the selling price, colors, and sizes in stock. Credit cost: 200 credits per call.
//
// GET / POST /v2/hm/product
func (c *Client) HmProduct(ctx context.Context, params *HmProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hm_product"], params.params(), options)
}

// HmSearch — H&M Search. Search H&M by keyword and return product cards with the current selling price. Credit cost: 200 credits per call.
//
// GET / POST /v2/hm/search
func (c *Client) HmSearch(ctx context.Context, params *HmSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hm_search"], params.params(), options)
}

// HollywoodreporterArticle — The Hollywood Reporter Article. Read one The Hollywood Reporter story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/hollywoodreporter/article
func (c *Client) HollywoodreporterArticle(ctx context.Context, params *HollywoodreporterArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hollywoodreporter_article"], params.params(), options)
}

// HollywoodreporterSearch — The Hollywood Reporter Search. List The Hollywood Reporter stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/hollywoodreporter/search
func (c *Client) HollywoodreporterSearch(ctx context.Context, params *HollywoodreporterSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hollywoodreporter_search"], params.params(), options)
}

// HomestraAd — Homestra Ad. Retrieve detailed property listing data from Homestra, including price, size, location, features, photos, and nearby properties. Credit cost: 100 credits per call.
//
// GET / POST /v2/homestra/ad
func (c *Client) HomestraAd(ctx context.Context, params *HomestraAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["homestra_ad"], params.params(), options)
}

// HomestraSearch — Homestra Search. Search Homestra property listings using a direct search URL with filters, returning structured results with prices, sizes, locations, and photos. Credit cost: 100 credits per call.
//
// GET / POST /v2/homestra/search
func (c *Client) HomestraSearch(ctx context.Context, params *HomestraSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["homestra_search"], params.params(), options)
}

// HousingwireArticle — HousingWire Article. Read one HousingWire story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/housingwire/article
func (c *Client) HousingwireArticle(ctx context.Context, params *HousingwireArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["housingwire_article"], params.params(), options)
}

// HousingwireSearch — HousingWire Search. List HousingWire stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/housingwire/search
func (c *Client) HousingwireSearch(ctx context.Context, params *HousingwireSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["housingwire_search"], params.params(), options)
}

// HrdiveArticle — HR Dive Article. Read one HR Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/hrdive/article
func (c *Client) HrdiveArticle(ctx context.Context, params *HrdiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hrdive_article"], params.params(), options)
}

// HrdiveSearch — HR Dive Search. List HR Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/hrdive/search
func (c *Client) HrdiveSearch(ctx context.Context, params *HrdiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["hrdive_search"], params.params(), options)
}

// HuffpostArticle — HuffPost Article. Read one HuffPost story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/huffpost/article
func (c *Client) HuffpostArticle(ctx context.Context, params *HuffpostArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huffpost_article"], params.params(), options)
}

// HuffpostSearch — HuffPost Search. List HuffPost stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/huffpost/search
func (c *Client) HuffpostSearch(ctx context.Context, params *HuffpostSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huffpost_search"], params.params(), options)
}

// HuggingfaceModel — Hugging Face Model. Read one public Hugging Face model by an id such as google-bert/bert-base-uncased. Credit cost: 100 credits per call.
//
// GET / POST /v2/huggingface/model
func (c *Client) HuggingfaceModel(ctx context.Context, params *HuggingfaceModelParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huggingface_model"], params.params(), options)
}

// HuggingfaceSearch — Hugging Face Search. Search the public Hugging Face models API by keyword and follow pagination.next to the next cursor page. Credit cost: 100 credits per call.
//
// GET / POST /v2/huggingface/search
func (c *Client) HuggingfaceSearch(ctx context.Context, params *HuggingfaceSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huggingface_search"], params.params(), options)
}

// HuutoAd — Huuto Ad. One Huuto ad. query is the full /kohteet/ URL from search. Credit cost: 100 credits per call.
//
// GET / POST /v2/huuto/ad
func (c *Client) HuutoAd(ctx context.Context, params *HuutoAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huuto_ad"], params.params(), options)
}

// HuutoSearch — Huuto Search. Auctions and buy-now ads on huuto.net. query is a keyword such as kirja, or a full search URL. page starts at 1. Credit cost: 100 credits per call.
//
// GET / POST /v2/huuto/search
func (c *Client) HuutoSearch(ctx context.Context, params *HuutoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["huuto_search"], params.params(), options)
}

// IdealistaProperty — Idealista Property. Extract full property details from an Idealista listing URL, including price, specs, photos by room, features, energy rating, and advertiser data. Credit cost: 300 credits per call.
//
// GET / POST /v2/idealista/property
func (c *Client) IdealistaProperty(ctx context.Context, params *IdealistaPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["idealista_property"], params.params(), options)
}

// IdealistaProvinces — Idealista Provinces. List the 50 Spanish provinces Idealista shows for homes for sale. Each row includes the sale search URL to pass as query to Idealista Search. Madrid is madrid-provincia. Credit cost: 300 credits per call.
//
// GET / POST /v2/idealista/provinces
func (c *Client) IdealistaProvinces(ctx context.Context, params *IdealistaProvincesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["idealista_provinces"], params.params(), options)
}

// IdealistaSearch — Idealista Search. Search Idealista listings from a search URL and retrieve prices, specs, photos, agency info, and pagination. Pass a province URL from /v2/idealista/provinces (results[].url) as query. Madrid is `https://www.idealista.com/venta-vivien… Credit cost: 300 credits per call.
//
// GET / POST /v2/idealista/search
func (c *Client) IdealistaSearch(ctx context.Context, params *IdealistaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["idealista_search"], params.params(), options)
}

// IdealoProduct — Idealo Product. Get an Idealo product from Spain, France, or Germany. URL or product id. Offers, shipping, specs, and images via WebUnlocker (300 credits). Credit cost: 300 credits per call.
//
// GET / POST /v2/idealo/product
func (c *Client) IdealoProduct(ctx context.Context, params *IdealoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["idealo_product"], params.params(), options)
}

// IdealoSearch — Idealo Search. Search Idealo Spain, France, and Germany. Keyword or search URL. Prices, shipping, ratings, and pagination via WebUnlocker (300 credits). Credit cost: 300 credits per call.
//
// GET / POST /v2/idealo/search
func (c *Client) IdealoSearch(ctx context.Context, params *IdealoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["idealo_search"], params.params(), options)
}

// IgnArticle — IGN Article. Read one IGN story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/ign/article
func (c *Client) IgnArticle(ctx context.Context, params *IgnArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ign_article"], params.params(), options)
}

// IgnSearch — IGN Search. List IGN stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/ign/search
func (c *Client) IgnSearch(ctx context.Context, params *IgnSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ign_search"], params.params(), options)
}

// IkeaProduct — IKEA Product. Extract full IKEA product details from a product URL, including price, gallery, variants, dimensions, and breadcrumb. Credit cost: 100 credits per call.
//
// GET / POST /v2/ikea/product
func (c *Client) IkeaProduct(ctx context.Context, params *IkeaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ikea_product"], params.params(), options)
}

// IkeaSearch — IKEA Search. Search IKEA products from a search URL and retrieve prices, ratings, dimensions, images, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/ikea/search
func (c *Client) IkeaSearch(ctx context.Context, params *IkeaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ikea_search"], params.params(), options)
}

// Immobilienscout24Property — ImmobilienScout24 Property. Read one ImmobilienScout24 expose by URL or numeric id. You get cold rent or purchase price, address, and area. Credit cost: 200 credits per call.
//
// GET / POST /v2/immobilienscout24/property
func (c *Client) Immobilienscout24Property(ctx context.Context, params *Immobilienscout24PropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["immobilienscout24_property"], params.params(), options)
}

// Immobilienscout24Search — ImmobilienScout24 Search. Search ImmobilienScout24 by region and property type. real_estate_type covers rent, buy, house, and land. Page with pagenumber. Credit cost: 200 credits per call.
//
// GET / POST /v2/immobilienscout24/search
func (c *Client) Immobilienscout24Search(ctx context.Context, params *Immobilienscout24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["immobilienscout24_search"], params.params(), options)
}

// Immoscout24chSearch — ImmoScout24 Switzerland Search. Search ImmoScout24.ch listings by city or search URL and retrieve the CHF price, rooms, living area, and address. Property pages are not available. Credit cost: 200 credits per call.
//
// GET / POST /v2/immoscout24ch/search
func (c *Client) Immoscout24chSearch(ctx context.Context, params *Immoscout24chSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["immoscout24ch_search"], params.params(), options)
}

// ImmoweltProperty — Immowelt Property. Extract full property details from an Immowelt listing URL, including price, specs, photo gallery, energy certificate, location, and contact data. Credit cost: 200 credits per call.
//
// GET / POST /v2/immowelt/property
func (c *Client) ImmoweltProperty(ctx context.Context, params *ImmoweltPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["immowelt_property"], params.params(), options)
}

// ImmoweltSearch — Immowelt Search. Search Immowelt listings from a search URL and retrieve prices, specs, photos, agency info, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/immowelt/search
func (c *Client) ImmoweltSearch(ctx context.Context, params *ImmoweltSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["immowelt_search"], params.params(), options)
}

// ImoveiswebProperty — ImoveisWeb Property. Read one Imobiliária Aquários listing from its imoveisweb.com.br URL. price_display is rebuilt from the asking amount. Credit cost: 100 credits per call.
//
// GET / POST /v2/imoveisweb/property
func (c *Client) ImoveiswebProperty(ctx context.Context, params *ImoveiswebPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["imoveisweb_property"], params.params(), options)
}

// ImoveiswebSearch — ImoveisWeb Search. Search the Imobiliária Aquários catalog on imoveisweb.com.br. Pass a catalog name such as casas. price_display is rebuilt from the asking amount. Credit cost: 100 credits per call.
//
// GET / POST /v2/imoveisweb/search
func (c *Client) ImoveiswebSearch(ctx context.Context, params *ImoveiswebSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["imoveisweb_search"], params.params(), options)
}

// IndeedCompanyInfo — Indeed Company Info. Indeed Company Info API. Full employer profile by slug or URL. Browser rendering returns headcount, revenue, industry and FAQ or review blocks. Credit cost: 200 credits per call.
//
// GET / POST /v2/indeed/company/info
func (c *Client) IndeedCompanyInfo(ctx context.Context, params *IndeedCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indeed_company_info"], params.params(), options)
}

// IndeedCompanySearch — Indeed Company Search. Indeed Company Search API. Search fr.indeed.com employer profiles by keyword or URL. Browser rendering returns ratings, industry and profile links. Credit cost: 200 credits per call.
//
// GET / POST /v2/indeed/company/search
func (c *Client) IndeedCompanySearch(ctx context.Context, params *IndeedCompanySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indeed_company_search"], params.params(), options)
}

// IndeedJobInfo — Indeed Job Info. Indeed Job Info API. Fetch a full job posting by viewjob URL, sponsored click URL or job key. Browser rendering returns description and structured salary. Credit cost: 200 credits per call.
//
// GET / POST /v2/indeed/job/info
func (c *Client) IndeedJobInfo(ctx context.Context, params *IndeedJobInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indeed_job_info"], params.params(), options)
}

// IndeedJobSalary — Indeed Job Salary. Indeed Job Salary API. Career salary aggregates by job title slug or URL. Browser rendering returns median, percentiles and top paying cities. Credit cost: 200 credits per call.
//
// GET / POST /v2/indeed/job/salary
func (c *Client) IndeedJobSalary(ctx context.Context, params *IndeedJobSalaryParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indeed_job_salary"], params.params(), options)
}

// IndeedJobSearch — Indeed Job Search. Indeed Job Search API. Search fr.indeed.com job listings by keyword or URL. Browser rendering returns cards with salary snippets and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/indeed/job/search
func (c *Client) IndeedJobSearch(ctx context.Context, params *IndeedJobSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indeed_job_search"], params.params(), options)
}

// IndependentArticle — The Independent Article. Read one The Independent story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/independent/article
func (c *Client) IndependentArticle(ctx context.Context, params *IndependentArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["independent_article"], params.params(), options)
}

// IndependentSearch — The Independent Search. List The Independent stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/independent/search
func (c *Client) IndependentSearch(ctx context.Context, params *IndependentSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["independent_search"], params.params(), options)
}

// IndiehackersProduct — Indie Hackers Product. Fetch one Indie Hackers product, including tagline, website, revenue, founders, and milestones. Credit cost: 100 credits per call.
//
// GET / POST /v2/indiehackers/product
func (c *Client) IndiehackersProduct(ctx context.Context, params *IndiehackersProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indiehackers_product"], params.params(), options)
}

// IndiehackersSearch — Indie Hackers Search. Search Indie Hackers products by keyword or slug, or list the public product directory. Credit cost: 100 credits per call.
//
// GET / POST /v2/indiehackers/search
func (c *Client) IndiehackersSearch(ctx context.Context, params *IndiehackersSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["indiehackers_search"], params.params(), options)
}

// InetProduct — Inet Product. Read one Inet.se product by article number or URL, including SEK price, specs, and warehouse stock. Credit cost: 100 credits per call.
//
// GET / POST /v2/inet/product
func (c *Client) InetProduct(ctx context.Context, params *InetProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inet_product"], params.params(), options)
}

// InetSearch — Inet Search. Search Inet.se by keyword or category. Prices are inc-VAT SEK, with the next page URL when more results exist. Credit cost: 100 credits per call.
//
// GET / POST /v2/inet/search
func (c *Client) InetSearch(ctx context.Context, params *InetSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inet_search"], params.params(), options)
}

// InkstickArticle — Inkstick Article. Read one Inkstick story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/inkstick/article
func (c *Client) InkstickArticle(ctx context.Context, params *InkstickArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inkstick_article"], params.params(), options)
}

// InkstickSearch — Inkstick Search. List Inkstick stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/inkstick/search
func (c *Client) InkstickSearch(ctx context.Context, params *InkstickSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inkstick_search"], params.params(), options)
}

// InmanArticle — Inman Article. Read one Inman story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/inman/article
func (c *Client) InmanArticle(ctx context.Context, params *InmanArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inman_article"], params.params(), options)
}

// InmanSearch — Inman Search. List Inman stories from the front page or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/inman/search
func (c *Client) InmanSearch(ctx context.Context, params *InmanSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inman_search"], params.params(), options)
}

// Inmuebles24Ad — Inmuebles24 Ad. Read one Inmuebles24 listing from its URL. Returns the price, the covered area, the address and the full listing text. Credit cost: 200 credits per call.
//
// GET / POST /v2/inmuebles24/ad
func (c *Client) Inmuebles24Ad(ctx context.Context, params *Inmuebles24AdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inmuebles24_ad"], params.params(), options)
}

// Inmuebles24Search — Inmuebles24 Search. Search Inmuebles24 listings by place or results URL. Returns price, location, area and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/inmuebles24/search
func (c *Client) Inmuebles24Search(ctx context.Context, params *Inmuebles24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["inmuebles24_search"], params.params(), options)
}

// InsideclimatenewsArticle — Inside Climate News Article. Read one Inside Climate News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/insideclimatenews/article
func (c *Client) InsideclimatenewsArticle(ctx context.Context, params *InsideclimatenewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["insideclimatenews_article"], params.params(), options)
}

// InsideclimatenewsSearch — Inside Climate News Search. List Inside Climate News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/insideclimatenews/search
func (c *Client) InsideclimatenewsSearch(ctx context.Context, params *InsideclimatenewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["insideclimatenews_search"], params.params(), options)
}

// InstagramPostInfo — Instagram Post Info. Monitor competitors and market trends by scraping Instagram posts for valuable data. Credit cost: 100 credits per call.
//
// GET / POST /v2/instagram/post/info
func (c *Client) InstagramPostInfo(ctx context.Context, params *InstagramPostInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["instagram_post_info"], params.params(), options)
}

// InstagramUserInfo — Instagram User Info. Gather user insights efficiently from Instagram for targeted marketing strategies. Credit cost: 100 credits per call.
//
// GET / POST /v2/instagram/user/info
func (c *Client) InstagramUserInfo(ctx context.Context, params *InstagramUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["instagram_user_info"], params.params(), options)
}

// IntermarcheProduct — Intermarché Product. Read one Intermarché product for a chosen store. Pass an EAN or a product URL plus the shop id. Credit cost: 300 credits per call.
//
// GET / POST /v2/intermarche/product
func (c *Client) IntermarcheProduct(ctx context.Context, params *IntermarcheProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["intermarche_product"], params.params(), options)
}

// IntermarcheSearch — Intermarché Search. Search Intermarché groceries for one store. Pass a keyword and the shop id from the store finder, then page the aisle. Credit cost: 300 credits per call.
//
// GET / POST /v2/intermarche/search
func (c *Client) IntermarcheSearch(ctx context.Context, params *IntermarcheSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["intermarche_search"], params.params(), options)
}

// IntersportProduct — Intersport Product. Read one Intersport product from its URL. You get price, brand, and the product details. Credit cost: 200 credits per call.
//
// GET / POST /v2/intersport/product
func (c *Client) IntersportProduct(ctx context.Context, params *IntersportProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["intersport_product"], params.params(), options)
}

// IntersportSearch — Intersport Search. Search Intersport by keyword and page the sports grid. Cards include title, price, and product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/intersport/search
func (c *Client) IntersportSearch(ctx context.Context, params *IntersportSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["intersport_search"], params.params(), options)
}

// JameseditionProperty — JamesEdition Property. Read one JamesEdition listing from its URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/jamesedition/property
func (c *Client) JameseditionProperty(ctx context.Context, params *JameseditionPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jamesedition_property"], params.params(), options)
}

// JameseditionSearch — JamesEdition Search. Search JamesEdition luxury homes by keyword or by a results URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/jamesedition/search
func (c *Client) JameseditionSearch(ctx context.Context, params *JameseditionSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jamesedition_search"], params.params(), options)
}

// JeuneafriqueArticle — Jeune Afrique Article. Read one Jeune Afrique story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/jeuneafrique/article
func (c *Client) JeuneafriqueArticle(ctx context.Context, params *JeuneafriqueArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jeuneafrique_article"], params.params(), options)
}

// JeuneafriqueSearch — Jeune Afrique Search. List Jeune Afrique stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/jeuneafrique/search
func (c *Client) JeuneafriqueSearch(ctx context.Context, params *JeuneafriqueSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jeuneafrique_search"], params.params(), options)
}

// JeuxvideoArticle — Jeuxvideo.com Article. Read one Jeuxvideo.com story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/jeuxvideo/article
func (c *Client) JeuxvideoArticle(ctx context.Context, params *JeuxvideoArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jeuxvideo_article"], params.params(), options)
}

// JeuxvideoSearch — Jeuxvideo.com Search. List Jeuxvideo.com stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/jeuxvideo/search
func (c *Client) JeuxvideoSearch(ctx context.Context, params *JeuxvideoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jeuxvideo_search"], params.params(), options)
}

// Jobs — Jobs. Poll the status, progress (0–100) and result of a job started with is_async=true. Credit cost: 0 credits per call (free of charge). Polling consumes no credits (the originating call is billed once, when the job completes, including a job ending in `404` unless the endpoint says a `404` is not billed). It does not count against your API key's request quotas and stays available once a quota is reached; it does count toward your rate limits.
//
// GET /v1/jobs/{id}
func (c *Client) Jobs(ctx context.Context, params *JobsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jobs"], params.params(), options)
}

// JofogasAd — Jófogás Ad. Read one Jófogás ad, including its price, location, date, description, images, and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/jofogas/ad
func (c *Client) JofogasAd(ctx context.Context, params *JofogasAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jofogas_ad"], params.params(), options)
}

// JofogasSearch — Jófogás Search. List Jófogás classifieds for a keyword or a search URL, with price, location, and the date the card publishes. Credit cost: 100 credits per call.
//
// GET / POST /v2/jofogas/search
func (c *Client) JofogasSearch(ctx context.Context, params *JofogasSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["jofogas_search"], params.params(), options)
}

// JoybuyProduct — Joybuy Product. Extract one Joybuy product from its URL or SKU: price, currency, stock, images, GTIN, categories, specifications and delivery. Credit cost: 200 credits per call.
//
// GET / POST /v2/joybuy/product
func (c *Client) JoybuyProduct(ctx context.Context, params *JoybuyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["joybuy_product"], params.params(), options)
}

// JoybuySearch — Joybuy Search. Search Joybuy product cards from a keyword or a search URL. Returns the SKU, URL, price, currency, brand, stock, rating and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/joybuy/search
func (c *Client) JoybuySearch(ctx context.Context, params *JoybuySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["joybuy_search"], params.params(), options)
}

// KffhealthnewsArticle — KFF Health News Article. Read one KFF Health News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/kffhealthnews/article
func (c *Client) KffhealthnewsArticle(ctx context.Context, params *KffhealthnewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kffhealthnews_article"], params.params(), options)
}

// KffhealthnewsSearch — KFF Health News Search. List KFF Health News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/kffhealthnews/search
func (c *Client) KffhealthnewsSearch(ctx context.Context, params *KffhealthnewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kffhealthnews_search"], params.params(), options)
}

// KickUserInfo — Kick User Info. Retrieve complete public channel data from Kick including streamer profile, follower count, live status, and recent categories. Credit cost: 100 credits per call.
//
// GET / POST /v2/kick/user/info
func (c *Client) KickUserInfo(ctx context.Context, params *KickUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kick_user_info"], params.params(), options)
}

// KijijiAd — Kijiji Ad. Read one Kijiji ad from its id or URL. You get the asking price, the title, and the city. Credit cost: 100 credits per call.
//
// GET / POST /v2/kijiji/ad
func (c *Client) KijijiAd(ctx context.Context, params *KijijiAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kijiji_ad"], params.params(), options)
}

// KijijiSearch — Kijiji Search. Search Kijiji with a results URL or a city and category. Language can be English or French. Page through classified ads. Credit cost: 100 credits per call.
//
// GET / POST /v2/kijiji/search
func (c *Client) KijijiSearch(ctx context.Context, params *KijijiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kijiji_search"], params.params(), options)
}

// KleinanzeigenAd — Kleinanzeigen Ad. Read one Kleinanzeigen ad, including its price, location, date, description, images, and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/kleinanzeigen/ad
func (c *Client) KleinanzeigenAd(ctx context.Context, params *KleinanzeigenAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kleinanzeigen_ad"], params.params(), options)
}

// KleinanzeigenSearch — Kleinanzeigen Search. List Kleinanzeigen classifieds for a keyword or a search URL, with price, location, and the date the card shows. Credit cost: 100 credits per call.
//
// GET / POST /v2/kleinanzeigen/search
func (c *Client) KleinanzeigenSearch(ctx context.Context, params *KleinanzeigenSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kleinanzeigen_search"], params.params(), options)
}

// KomplettProduct — Komplett Product. One product on komplett.no. query is the full product URL. Prices stay in NOK. iPhone 18 Pro 256GB burgundy is 15990 NOK, displayed 15 990,-, brand Apple, availability 20+ stk. på lager. Credit cost: 200 credits per call.
//
// GET / POST /v2/komplett/product
func (c *Client) KomplettProduct(ctx context.Context, params *KomplettProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["komplett_product"], params.params(), options)
}

// KomplettSearch — Komplett Search. Search komplett.no. query is a keyword such as iphone, or a full search URL. Prices stay in NOK. Credit cost: 200 credits per call.
//
// GET / POST /v2/komplett/search
func (c *Client) KomplettSearch(ctx context.Context, params *KomplettSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["komplett_search"], params.params(), options)
}

// KoreaheraldArticle — The Korea Herald Article. Read one The Korea Herald story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/koreaherald/article
func (c *Client) KoreaheraldArticle(ctx context.Context, params *KoreaheraldArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["koreaherald_article"], params.params(), options)
}

// KoreaheraldSearch — The Korea Herald Search. List The Korea Herald stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/koreaherald/search
func (c *Client) KoreaheraldSearch(ctx context.Context, params *KoreaheraldSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["koreaherald_search"], params.params(), options)
}

// KotakuArticle — Kotaku Article. Read one Kotaku story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/kotaku/article
func (c *Client) KotakuArticle(ctx context.Context, params *KotakuArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kotaku_article"], params.params(), options)
}

// KotakuSearch — Kotaku Search. List Kotaku stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/kotaku/search
func (c *Client) KotakuSearch(ctx context.Context, params *KotakuSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kotaku_search"], params.params(), options)
}

// KrebsArticle — Krebs on Security Article. Read one Krebs on Security story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/krebs/article
func (c *Client) KrebsArticle(ctx context.Context, params *KrebsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["krebs_article"], params.params(), options)
}

// KrebsSearch — Krebs on Security Search. List Krebs on Security stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/krebs/search
func (c *Client) KrebsSearch(ctx context.Context, params *KrebsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["krebs_search"], params.params(), options)
}

// KrogerProduct — Kroger Product. Read one Kroger product by UPC. The sheet uses the same default store as search. You get the shelf price and the previous price when Kroger shows one. Credit cost: 200 credits per call.
//
// GET / POST /v2/kroger/product
func (c *Client) KrogerProduct(ctx context.Context, params *KrogerProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kroger_product"], params.params(), options)
}

// KrogerSearch — Kroger Search. Search Kroger groceries by keyword and page the results. Prices come from the default pickup store returned in the response. A location id you pass is not applied. Credit cost: 200 credits per call.
//
// GET / POST /v2/kroger/search
func (c *Client) KrogerSearch(ctx context.Context, params *KrogerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["kroger_search"], params.params(), options)
}

// LacroixArticle — La Croix Article. Read one La Croix story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lacroix/article
func (c *Client) LacroixArticle(ctx context.Context, params *LacroixArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lacroix_article"], params.params(), options)
}

// LacroixSearch — La Croix Search. List La Croix stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lacroix/search
func (c *Client) LacroixSearch(ctx context.Context, params *LacroixSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lacroix_search"], params.params(), options)
}

// LamudiAd — Lamudi Ad. Get a full Lamudi listing by URL: price, area, amenities, coordinates, images, and agent (browser rendering, 200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/lamudi/ad
func (c *Client) LamudiAd(ctx context.Context, params *LamudiAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lamudi_ad"], params.params(), options)
}

// LamudiSearch — Lamudi Search. Search Lamudi Philippines and Indonesia listings. Pass a search URL in query, or use location and filters. Prices, area, rooms, coordinates, tags, and pagination via browser rendering (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/lamudi/search
func (c *Client) LamudiSearch(ctx context.Context, params *LamudiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lamudi_search"], params.params(), options)
}

// LatimesArticle — Los Angeles Times Article. Read one Los Angeles Times story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/latimes/article
func (c *Client) LatimesArticle(ctx context.Context, params *LatimesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["latimes_article"], params.params(), options)
}

// LatimesSearch — Los Angeles Times Search. List Los Angeles Times stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/latimes/search
func (c *Client) LatimesSearch(ctx context.Context, params *LatimesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["latimes_search"], params.params(), options)
}

// LaunchingnextSearch — Launching Next Search. List Launching Next startups from a topic keyword or a listing page URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/launchingnext/search
func (c *Client) LaunchingnextSearch(ctx context.Context, params *LaunchingnextSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["launchingnext_search"], params.params(), options)
}

// LaunchingnextStartup — Launching Next Startup. Fetch one Launching Next startup, including tagline, website, publish date, and screenshots. Credit cost: 100 credits per call.
//
// GET / POST /v2/launchingnext/startup
func (c *Client) LaunchingnextStartup(ctx context.Context, params *LaunchingnextStartupParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["launchingnext_startup"], params.params(), options)
}

// LeboncoinAd — Leboncoin Ad. Extract full details from a Leboncoin ad including price, location, attributes, seller info, and images. Returns structured JSON by default, or raw HTML on demand. Credit cost: 100 credits per call.
//
// GET / POST /v2/leboncoin/ad
func (c *Client) LeboncoinAd(ctx context.Context, params *LeboncoinAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leboncoin_ad"], params.params(), options)
}

// LeboncoinSearch — Leboncoin Search. Scrape Leboncoin search results or category pages by URL, returning paginated listings with price, location, and attributes. Returns structured JSON. return_page_source is deprecated and returns 400. Credit cost: 100 credits per call.
//
// GET / POST /v2/leboncoin/search
func (c *Client) LeboncoinSearch(ctx context.Context, params *LeboncoinSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leboncoin_search"], params.params(), options)
}

// LeboncoinSearchAPI — Leboncoin Search API. Search Leboncoin listings via structured POST API with advanced filters for category, location, price range, seller type, and sorting. Credit cost: 100 credits per call.
//
// POST /v2/leboncoin/search_api
func (c *Client) LeboncoinSearchAPI(ctx context.Context, params *LeboncoinSearchAPIParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leboncoin_search_api"], params.params(), options)
}

// LefigaroArticle — Le Figaro Article. Read one Le Figaro story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lefigaro/article
func (c *Client) LefigaroArticle(ctx context.Context, params *LefigaroArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lefigaro_article"], params.params(), options)
}

// LefigaroSearch — Le Figaro Search. List Le Figaro stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lefigaro/search
func (c *Client) LefigaroSearch(ctx context.Context, params *LefigaroSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lefigaro_search"], params.params(), options)
}

// LegoProduct — LEGO Product. Read a LEGO set on www.lego.com, including the selling price and whether it can be added to the cart. Credit cost: 200 credits per call.
//
// GET / POST /v2/lego/product
func (c *Client) LegoProduct(ctx context.Context, params *LegoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lego_product"], params.params(), options)
}

// LegoSearch — LEGO Search. Search a LEGO shop on www.lego.com and return set cards with the selling price. Credit cost: 200 credits per call.
//
// GET / POST /v2/lego/search
func (c *Client) LegoSearch(ctx context.Context, params *LegoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lego_search"], params.params(), options)
}

// LemondeArticle — Le Monde Article. Read one Le Monde story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lemonde/article
func (c *Client) LemondeArticle(ctx context.Context, params *LemondeArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lemonde_article"], params.params(), options)
}

// LemondeSearch — Le Monde Search. List Le Monde stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lemonde/search
func (c *Client) LemondeSearch(ctx context.Context, params *LemondeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lemonde_search"], params.params(), options)
}

// LenovoProduct — Lenovo Product. Extract a Lenovo product page by URL: id, name, price, currency, availability, images, and description (browser rendering, 200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/lenovo/product
func (c *Client) LenovoProduct(ctx context.Context, params *LenovoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lenovo_product"], params.params(), options)
}

// LenovoSearch — Lenovo Search. Search Lenovo products by keyword or listing URL. Returns product id, price, currency, series, and availability via browser rendering (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/lenovo/search
func (c *Client) LenovoSearch(ctx context.Context, params *LenovoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lenovo_search"], params.params(), options)
}

// LeparisienArticle — Le Parisien Article. Read one Le Parisien story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/leparisien/article
func (c *Client) LeparisienArticle(ctx context.Context, params *LeparisienArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leparisien_article"], params.params(), options)
}

// LeparisienSearch — Le Parisien Search. List Le Parisien stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/leparisien/search
func (c *Client) LeparisienSearch(ctx context.Context, params *LeparisienSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leparisien_search"], params.params(), options)
}

// LequipeArticle — L'Équipe Article. Read one L'Équipe story: headline, byline, timestamps, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/lequipe/article
func (c *Client) LequipeArticle(ctx context.Context, params *LequipeArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lequipe_article"], params.params(), options)
}

// LequipeSearch — L'Équipe Search. List L'Équipe stories from the front page, a section URL, or a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/lequipe/search
func (c *Client) LequipeSearch(ctx context.Context, params *LequipeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lequipe_search"], params.params(), options)
}

// LeroymerlinProduct — Leroy Merlin Product. Live Leroy Merlin product detail for France and Romania from a URL or identifier: offers, currency, images, features and store context. Credit cost: 300 credits per call.
//
// GET / POST /v2/leroymerlin/product
func (c *Client) LeroymerlinProduct(ctx context.Context, params *LeroymerlinProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leroymerlin_product"], params.params(), options)
}

// LeroymerlinSearch — Leroy Merlin Search. Live Leroy Merlin search across France and Romania: title, URL, price, currency, brand, seller, rating and pagination. Credit cost: 300 credits per call.
//
// GET / POST /v2/leroymerlin/search
func (c *Client) LeroymerlinSearch(ctx context.Context, params *LeroymerlinSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["leroymerlin_search"], params.params(), options)
}

// LesechosArticle — Les Echos Article. Read one Les Echos story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lesechos/article
func (c *Client) LesechosArticle(ctx context.Context, params *LesechosArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lesechos_article"], params.params(), options)
}

// LesechosSearch — Les Echos Search. List Les Echos stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lesechos/search
func (c *Client) LesechosSearch(ctx context.Context, params *LesechosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lesechos_search"], params.params(), options)
}

// LexpressArticle — L'Express Article. Read one L'Express story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lexpress/article
func (c *Client) LexpressArticle(ctx context.Context, params *LexpressArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lexpress_article"], params.params(), options)
}

// LexpressSearch — L'Express Search. List L'Express stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lexpress/search
func (c *Client) LexpressSearch(ctx context.Context, params *LexpressSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lexpress_search"], params.params(), options)
}

// LidlProduct — Lidl Product. Lidl Product API: fetch full product page data from a Lidl URL or ERP id. Returns pricing, images, description, availability and category via Nuxt SSR parsing. Credit cost: 100 credits per call.
//
// GET / POST /v2/lidl/product
func (c *Client) LidlProduct(ctx context.Context, params *LidlProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lidl_product"], params.params(), options)
}

// LidlSearch — Lidl Search. Lidl Search API: search product listings by keyword or URL across Lidl online shops in 27 countries. Parses Nuxt SSR payload from HTML; returns prices, ratings, brand and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/lidl/search
func (c *Client) LidlSearch(ctx context.Context, params *LidlSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lidl_search"], params.params(), options)
}

// LinkedinCompanyInfo — LinkedIn Company Info. LinkedIn Company Info API. Fetch firmographics by LinkedIn slug, URL, company ID, or reverse domain lookup (guideflow.com). Industry, headcount, HQ, posts, and more. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/company/info
func (c *Client) LinkedinCompanyInfo(ctx context.Context, params *LinkedinCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_company_info"], params.params(), options)
}

// LinkedinJobCount — LinkedIn Job Count. Obtain real-time job counts on LinkedIn by industry, region, and role for strategic planning. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/job/count
func (c *Client) LinkedinJobCount(ctx context.Context, params *LinkedinJobCountParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_job_count"], params.params(), options)
}

// LinkedinJobInfo — LinkedIn Job Info. Dive into LinkedIn job data and trends for in-depth labor market insights. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/job/info
func (c *Client) LinkedinJobInfo(ctx context.Context, params *LinkedinJobInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_job_info"], params.params(), options)
}

// LinkedinJobSearch — LinkedIn Job Search. Experience advanced job data extraction from LinkedIn, enhancing your recruitment strategy. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/job/search
func (c *Client) LinkedinJobSearch(ctx context.Context, params *LinkedinJobSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_job_search"], params.params(), options)
}

// LinkedinJobSuggest — LinkedIn Job Suggest. Get personalized job suggestions based on keywords or locations to streamline your job search. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/job/suggest
func (c *Client) LinkedinJobSuggest(ctx context.Context, params *LinkedinJobSuggestParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_job_suggest"], params.params(), options)
}

// LinkedinPostInfo — LinkedIn Post Info. Simplify LinkedIn post retrieval with our efficient API for enhanced content analysis. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/post/info
func (c *Client) LinkedinPostInfo(ctx context.Context, params *LinkedinPostInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_post_info"], params.params(), options)
}

// LinkedinProductInfo — LinkedIn Product Info. Gain competitive insights with detailed LinkedIn product information for strategic advantage. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/product/info
func (c *Client) LinkedinProductInfo(ctx context.Context, params *LinkedinProductInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_product_info"], params.params(), options)
}

// LinkedinProfileInfo — LinkedIn Profile Info. Streamline recruitment and business development by extracting valuable LinkedIn profile insights. Credit cost: 100 credits per call.
//
// GET / POST /v2/linkedin/profile/info
func (c *Client) LinkedinProfileInfo(ctx context.Context, params *LinkedinProfileInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedin_profile_info"], params.params(), options)
}

// LinkedinadlibraryAd — LinkedIn Ad Library Ad. Get one LinkedIn Ad Library creative by URL or id: copy, CTA, payer, impressions, and targeting (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/linkedinadlibrary/ad
func (c *Client) LinkedinadlibraryAd(ctx context.Context, params *LinkedinadlibraryAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedinadlibrary_ad"], params.params(), options)
}

// LinkedinadlibrarySearch — LinkedIn Ad Library Search. Search the LinkedIn Ad Library by advertiser, keyword, country, and date. Returns ad cards and pagination (200 credits). Credit cost: 200 credits per call.
//
// GET / POST /v2/linkedinadlibrary/search
func (c *Client) LinkedinadlibrarySearch(ctx context.Context, params *LinkedinadlibrarySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["linkedinadlibrary_search"], params.params(), options)
}

// LobsArticle — L'Obs Article. Read one L'Obs story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/lobs/article
func (c *Client) LobsArticle(ctx context.Context, params *LobsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lobs_article"], params.params(), options)
}

// LobsSearch — L'Obs Search. List L'Obs stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/lobs/search
func (c *Client) LobsSearch(ctx context.Context, params *LobsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["lobs_search"], params.params(), options)
}

// LoopnetProperty — LoopNet Property. Read one LoopNet commercial listing from its URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/loopnet/property
func (c *Client) LoopnetProperty(ctx context.Context, params *LoopnetPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["loopnet_property"], params.params(), options)
}

// LoopnetSearch — LoopNet Search. Search LoopNet commercial listings by city or by a results URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/loopnet/search
func (c *Client) LoopnetSearch(ctx context.Context, params *LoopnetSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["loopnet_search"], params.params(), options)
}

// MacysProduct — Macy's Product. Read a Macy's product from its URL or numeric id. Credit cost: 100 credits per call.
//
// GET / POST /v2/macys/product
func (c *Client) MacysProduct(ctx context.Context, params *MacysProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["macys_product"], params.params(), options)
}

// MacysSearch — Macy's Search. Search Macy's by keyword or a macys.com URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/macys/search
func (c *Client) MacysSearch(ctx context.Context, params *MacysSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["macys_search"], params.params(), options)
}

// MaerskTracking — Maersk Tracking. Track a Maersk container or BOL: origin, destination, current milestone and full transport-plan events via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/maersk/tracking
func (c *Client) MaerskTracking(ctx context.Context, params *MaerskTrackingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["maersk_tracking"], params.params(), options)
}

// MangoProduct — Mango Product. Fetch a Mango product by URL, including the selling price and sizes in stock. Credit cost: 100 credits per call.
//
// GET / POST /v2/mango/product
func (c *Client) MangoProduct(ctx context.Context, params *MangoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mango_product"], params.params(), options)
}

// MangoSearch — Mango Search. Search Mango by keyword and return product cards with the current selling price. Credit cost: 100 credits per call.
//
// GET / POST /v2/mango/search
func (c *Client) MangoSearch(ctx context.Context, params *MangoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mango_search"], params.params(), options)
}

// ManomanoProduct — ManoMano Product. Read a ManoMano product URL. The body is the product page: brand and seller are objects, and the current price is price.primary_price.amount_with_vat. Credit cost: 200 credits per call.
//
// GET / POST /v2/manomano/product
func (c *Client) ManomanoProduct(ctx context.Context, params *ManomanoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["manomano_product"], params.params(), options)
}

// ManomanoProductOffer — ManoMano Product Offer. List the other sellers for a ManoMano product id. Each offer adds price and price_display on top of the site offer. Credit cost: 100 credits per call.
//
// GET / POST /v2/manomano/product/offer
func (c *Client) ManomanoProductOffer(ctx context.Context, params *ManomanoProductOfferParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["manomano_product_offer"], params.params(), options)
}

// ManomanoSearch — ManoMano Search. Read a ManoMano category URL or keyword. Each card keeps the site fields and adds prices.main, brand_name, and image_fullpath. pagination.next is a boolean. Credit cost: 200 credits per call.
//
// GET / POST /v2/manomano/search
func (c *Client) ManomanoSearch(ctx context.Context, params *ManomanoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["manomano_search"], params.params(), options)
}

// MarianneArticle — Marianne Article. Read one Marianne story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/marianne/article
func (c *Client) MarianneArticle(ctx context.Context, params *MarianneArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marianne_article"], params.params(), options)
}

// MarianneSearch — Marianne Search. List Marianne stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/marianne/search
func (c *Client) MarianneSearch(ctx context.Context, params *MarianneSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marianne_search"], params.params(), options)
}

// MarketingdiveArticle — Marketing Dive Article. Read one Marketing Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/marketingdive/article
func (c *Client) MarketingdiveArticle(ctx context.Context, params *MarketingdiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marketingdive_article"], params.params(), options)
}

// MarketingdiveSearch — Marketing Dive Search. List Marketing Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/marketingdive/search
func (c *Client) MarketingdiveSearch(ctx context.Context, params *MarketingdiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marketingdive_search"], params.params(), options)
}

// MarktplaatsAd — Marktplaats Ad. Fetch one Marktplaats ad as a flat object, with price, location, and the posted date when the page publishes it. Credit cost: 100 credits per call.
//
// GET / POST /v2/marktplaats/ad
func (c *Client) MarktplaatsAd(ctx context.Context, params *MarktplaatsAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marktplaats_ad"], params.params(), options)
}

// MarktplaatsSearch — Marktplaats Search. List Marktplaats classifieds for a keyword or a search URL, with price, location, and the calendar date when the card prints one. Credit cost: 100 credits per call.
//
// GET / POST /v2/marktplaats/search
func (c *Client) MarktplaatsSearch(ctx context.Context, params *MarktplaatsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["marktplaats_search"], params.params(), options)
}

// MascusAd — Mascus Ad. Get full details for a Mascus used equipment listing: specs, price, seller and description. Credit cost: 100 credits per call.
//
// GET / POST /v2/mascus/ad
func (c *Client) MascusAd(ctx context.Context, params *MascusAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mascus_ad"], params.params(), options)
}

// MascusSearch — Mascus Search. Search used equipment listings on Mascus from a category URL, with pagination that keeps country and category filters. Credit cost: 100 credits per call.
//
// GET / POST /v2/mascus/search
func (c *Client) MascusSearch(ctx context.Context, params *MascusSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mascus_search"], params.params(), options)
}

// MediamarktProduct — MediaMarkt Product. Read one MediaMarkt product by id or product URL, in the region you choose. You get price, currency, EAN, and availability. Credit cost: 200 credits per call.
//
// GET / POST /v2/mediamarkt/product
func (c *Client) MediamarktProduct(ctx context.Context, params *MediamarktProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mediamarkt_product"], params.params(), options)
}

// MediamarktSearch — MediaMarkt Search. Search a MediaMarkt shop by keyword. Set region for Switzerland, Germany, Austria, and the other MediaMarktSaturn countries, then page the results. Credit cost: 200 credits per call.
//
// GET / POST /v2/mediamarkt/search
func (c *Client) MediamarktSearch(ctx context.Context, params *MediamarktSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mediamarkt_search"], params.params(), options)
}

// MekonomenProduct — Mekonomen Product. One car part from mekonomen.se. query is the full product URL. Prices stay in Swedish kronor. Credit cost: 200 credits per call.
//
// GET / POST /v2/mekonomen/product
func (c *Client) MekonomenProduct(ctx context.Context, params *MekonomenProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mekonomen_product"], params.params(), options)
}

// MekonomenSearch — Mekonomen Search. Car parts and accessories on mekonomen.se. query is a parts keyword such as oljefilter, or a full results URL. page starts at 1. Credit cost: 200 credits per call.
//
// GET / POST /v2/mekonomen/search
func (c *Client) MekonomenSearch(ctx context.Context, params *MekonomenSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mekonomen_search"], params.params(), options)
}

// MercariItem — Mercari Item. Retrieve one Mercari listing, including title, price, currency, photos, and the storefront region. Credit cost: 100 credits per call.
//
// GET / POST /v2/mercari/item
func (c *Client) MercariItem(ctx context.Context, params *MercariItemParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mercari_item"], params.params(), options)
}

// MercariSearch — Mercari Search. Search Mercari listings and return titles, prices, photos, and the next page token. Credit cost: 200 credits per call.
//
// GET / POST /v2/mercari/search
func (c *Client) MercariSearch(ctx context.Context, params *MercariSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mercari_search"], params.params(), options)
}

// MicrolaunchProduct — Microlaunch Product. Fetch one Microlaunch launch by URL or slug. Credit cost: 100 credits per call.
//
// GET / POST /v2/microlaunch/product
func (c *Client) MicrolaunchProduct(ctx context.Context, params *MicrolaunchProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["microlaunch_product"], params.params(), options)
}

// MicrolaunchSearch — Microlaunch Search. Search Microlaunch launches by keyword or by a tag or listing URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/microlaunch/search
func (c *Client) MicrolaunchSearch(ctx context.Context, params *MicrolaunchSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["microlaunch_search"], params.params(), options)
}

// MicromaniaProduct — Micromania Product. Read one Micromania product from its URL or product id. You get the price, brand, EAN, platform, and stock. Credit cost: 100 credits per call.
//
// GET / POST /v2/micromania/product
func (c *Client) MicromaniaProduct(ctx context.Context, params *MicromaniaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["micromania_product"], params.params(), options)
}

// MicromaniaSearch — Micromania Search. Search Micromania for a keyword or a Search-Show URL. Each card has the product id, name, brand, EAN, price, and stock. Credit cost: 200 credits per call.
//
// GET / POST /v2/micromania/search
func (c *Client) MicromaniaSearch(ctx context.Context, params *MicromaniaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["micromania_search"], params.params(), options)
}

// MilanunciosSearch — Milanuncios Search. List Milanuncios classifieds for a keyword or a search URL, with price, location, and the published date. Credit cost: 200 credits per call.
//
// GET / POST /v2/milanuncios/search
func (c *Client) MilanunciosSearch(ctx context.Context, params *MilanunciosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["milanuncios_search"], params.params(), options)
}

// MobileAd — Mobile Ad. Mobile Ad API. Fetch full car listing data from a mobile.de ad URL or numeric id. Returns pricing, specs, images and features via webunlocker. Credit cost: 300 credits per call.
//
// GET / POST /v2/mobile/ad
func (c *Client) MobileAd(ctx context.Context, params *MobileAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mobile_ad"], params.params(), options)
}

// MobileSearch — Mobile Search. Mobile Search API. Same mobile.de inventory for every locale. locale sets the language label and ad links, not which cars are returned. (300 credits) Credit cost: 300 credits per call.
//
// GET / POST /v2/mobile/search
func (c *Client) MobileSearch(ctx context.Context, params *MobileSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mobile_search"], params.params(), options)
}

// MongabayArticle — Mongabay Article. Read one Mongabay story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/mongabay/article
func (c *Client) MongabayArticle(ctx context.Context, params *MongabayArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mongabay_article"], params.params(), options)
}

// MongabaySearch — Mongabay Search. List Mongabay stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/mongabay/search
func (c *Client) MongabaySearch(ctx context.Context, params *MongabaySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mongabay_search"], params.params(), options)
}

// MoreleProduct — Morele Product. Read one morele.net product page. Flat JSON with PLN price, EAN, specs, and availability. Credit cost: 100 credits per call.
//
// GET / POST /v2/morele/product
func (c *Client) MoreleProduct(ctx context.Context, params *MoreleProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["morele_product"], params.params(), options)
}

// MoreleSearch — Morele Search. Search morele.net by keyword or search URL. Returns product cards with PLN prices and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/morele/search
func (c *Client) MoreleSearch(ctx context.Context, params *MoreleSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["morele_search"], params.params(), options)
}

// MotherjonesArticle — Mother Jones Article. Read one Mother Jones story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/motherjones/article
func (c *Client) MotherjonesArticle(ctx context.Context, params *MotherjonesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["motherjones_article"], params.params(), options)
}

// MotherjonesSearch — Mother Jones Search. List Mother Jones stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/motherjones/search
func (c *Client) MotherjonesSearch(ctx context.Context, params *MotherjonesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["motherjones_search"], params.params(), options)
}

// Motor1Article — Motor1 Article. Read one Motor1 story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/motor1/article
func (c *Client) Motor1Article(ctx context.Context, params *Motor1ArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["motor1_article"], params.params(), options)
}

// Motor1Search — Motor1 Search. List Motor1 stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/motor1/search
func (c *Client) Motor1Search(ctx context.Context, params *Motor1SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["motor1_search"], params.params(), options)
}

// MrbricolageSuggest — Mr.Bricolage Suggest. Live Mr.Bricolage product suggestions for a search keyword or EAN, including title, URL, image, price and currency. Credit cost: 300 credits per call.
//
// GET / POST /v2/mrbricolage/suggest
func (c *Client) MrbricolageSuggest(ctx context.Context, params *MrbricolageSuggestParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["mrbricolage_suggest"], params.params(), options)
}

// MscSearch — MSC Search. Search MSC sailings on the country sites. locale selects the market. An empty query opens that market's search. A full URL must stay on the same host and on /search. Credit cost: 200 credits per call.
//
// GET / POST /v2/msc/search
func (c *Client) MscSearch(ctx context.Context, params *MscSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["msc_search"], params.params(), options)
}

// MyntraProduct — Myntra Product. Read one Myntra product, including selling price, MRP, and the printed discount label. Credit cost: 200 credits per call.
//
// GET / POST /v2/myntra/product
func (c *Client) MyntraProduct(ctx context.Context, params *MyntraProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["myntra_product"], params.params(), options)
}

// MyntraSearch — Myntra Search. List Myntra products for a keyword or a search URL, with price and the printed discount label. Credit cost: 200 credits per call.
//
// GET / POST /v2/myntra/search
func (c *Client) MyntraSearch(ctx context.Context, params *MyntraSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["myntra_search"], params.params(), options)
}

// NationalmortgagenewsArticle — National Mortgage News Article. Read one National Mortgage News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/nationalmortgagenews/article
func (c *Client) NationalmortgagenewsArticle(ctx context.Context, params *NationalmortgagenewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nationalmortgagenews_article"], params.params(), options)
}

// NationalmortgagenewsSearch — National Mortgage News Search. List National Mortgage News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/nationalmortgagenews/search
func (c *Client) NationalmortgagenewsSearch(ctx context.Context, params *NationalmortgagenewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nationalmortgagenews_search"], params.params(), options)
}

// NbcnewsArticle — NBC News Article. Read one NBC News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/nbcnews/article
func (c *Client) NbcnewsArticle(ctx context.Context, params *NbcnewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nbcnews_article"], params.params(), options)
}

// NbcnewsSearch — NBC News Search. List NBC News stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/nbcnews/search
func (c *Client) NbcnewsSearch(ctx context.Context, params *NbcnewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nbcnews_search"], params.params(), options)
}

// NeweggProduct — Newegg Product. Read a Newegg product from an item number, catalog id, or URL. Returns price, specs, images, and seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/newegg/product
func (c *Client) NeweggProduct(ctx context.Context, params *NeweggProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["newegg_product"], params.params(), options)
}

// NeweggSearch — Newegg Search. Search Newegg by keyword or search URL. Returns item numbers, dollar prices, stock, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/newegg/search
func (c *Client) NeweggSearch(ctx context.Context, params *NeweggSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["newegg_search"], params.params(), options)
}

// News24Article — News24 Article. Read one News24 story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/news24/article
func (c *Client) News24Article(ctx context.Context, params *News24ArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["news24_article"], params.params(), options)
}

// News24Search — News24 Search. List News24 stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/news24/search
func (c *Client) News24Search(ctx context.Context, params *News24SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["news24_search"], params.params(), options)
}

// NewsweekArticle — Newsweek Article. Read one Newsweek story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/newsweek/article
func (c *Client) NewsweekArticle(ctx context.Context, params *NewsweekArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["newsweek_article"], params.params(), options)
}

// NewsweekSearch — Newsweek Search. List Newsweek stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/newsweek/search
func (c *Client) NewsweekSearch(ctx context.Context, params *NewsweekSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["newsweek_search"], params.params(), options)
}

// NikeProduct — Nike Product. Read a Nike product page. Credit cost: 100 credits per call.
//
// GET / POST /v2/nike/product
func (c *Client) NikeProduct(ctx context.Context, params *NikeProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nike_product"], params.params(), options)
}

// NorthdataCompany — North Data Company. North Data company profile: register, address, financials and history (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/northdata/company
func (c *Client) NorthdataCompany(ctx context.Context, params *NorthdataCompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["northdata_company"], params.params(), options)
}

// NorthdataSearch — North Data Search. Search North Data companies and people by name. Returns suggestion cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/northdata/search
func (c *Client) NorthdataSearch(ctx context.Context, params *NorthdataSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["northdata_search"], params.params(), options)
}

// NosArticle — NOS Article. Read one NOS story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/nos/article
func (c *Client) NosArticle(ctx context.Context, params *NosArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nos_article"], params.params(), options)
}

// NosSearch — NOS Search. List NOS stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/nos/search
func (c *Client) NosSearch(ctx context.Context, params *NosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nos_search"], params.params(), options)
}

// NovethicArticle — Novethic Article. Read one Novethic story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/novethic/article
func (c *Client) NovethicArticle(ctx context.Context, params *NovethicArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["novethic_article"], params.params(), options)
}

// NovethicSearch — Novethic Search. List Novethic stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/novethic/search
func (c *Client) NovethicSearch(ctx context.Context, params *NovethicSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["novethic_search"], params.params(), options)
}

// NPIProvider — NPI Provider. Fetch one NPPES provider or organization by 10-digit NPI or provider-view URL, including addresses and taxonomies. Credit cost: 100 credits per call.
//
// GET / POST /v2/npi/provider
func (c *Client) NPIProvider(ctx context.Context, params *NPIProviderParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["npi_provider"], params.params(), options)
}

// NPISearch — NPI Search. Search the NPPES NPI registry by person name, organization, or 10-digit NPI. With NPI-2, a text query is the organization name. total_results is null, and next is set only when the page is full. Credit cost: 100 credits per call.
//
// GET / POST /v2/npi/search
func (c *Client) NPISearch(ctx context.Context, params *NPISearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["npi_search"], params.params(), options)
}

// NprArticle — NPR Article. Read one NPR story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/npr/article
func (c *Client) NprArticle(ctx context.Context, params *NprArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["npr_article"], params.params(), options)
}

// NprSearch — NPR Search. List NPR stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/npr/search
func (c *Client) NprSearch(ctx context.Context, params *NprSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["npr_search"], params.params(), options)
}

// NypostArticle — New York Post Article. Read one New York Post story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/nypost/article
func (c *Client) NypostArticle(ctx context.Context, params *NypostArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nypost_article"], params.params(), options)
}

// NypostSearch — New York Post Search. List New York Post stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/nypost/search
func (c *Client) NypostSearch(ctx context.Context, params *NypostSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["nypost_search"], params.params(), options)
}

// OceanioSearch — Oceanio Search. Search Ocean.io by domain or company name to find the matching company, similar companies, contacts, and people. Credit cost: 100 credits per call.
//
// GET / POST /v2/oceanio/search
func (c *Client) OceanioSearch(ctx context.Context, params *OceanioSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["oceanio_search"], params.params(), options)
}

// OfferupSearch — OfferUp Search. List OfferUp classifieds for a keyword or a search URL, with price and location. Credit cost: 100 credits per call.
//
// GET / POST /v2/offerup/search
func (c *Client) OfferupSearch(ctx context.Context, params *OfferupSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["offerup_search"], params.params(), options)
}

// OlxAd — OLX Ad. Read one OLX ad from its URL, including OLX Brazil. You get the price, the location, the seller, the attributes, and the Entrega Fácil and online payment flags. Credit cost: 100 credits per call.
//
// GET / POST /v2/olx/ad
func (c *Client) OlxAd(ctx context.Context, params *OlxAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["olx_ad"], params.params(), options)
}

// OlxSearch — OLX Search. Search OLX by keyword in Brazil or seven other countries. Set region=br for OLX Brazil in reais, sort by newest, filter by price, Entrega Fácil or online payment. Region defaults to Poland. Credit cost: 100 credits per call.
//
// GET / POST /v2/olx/search
func (c *Client) OlxSearch(ctx context.Context, params *OlxSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["olx_search"], params.params(), options)
}

// OpenhuntsProduct — OpenHunts Product. Fetch one OpenHunts launch, including tagline, pricing, categories, platforms, and website. Credit cost: 100 credits per call.
//
// GET / POST /v2/openhunts/product
func (c *Client) OpenhuntsProduct(ctx context.Context, params *OpenhuntsProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["openhunts_product"], params.params(), options)
}

// OpenhuntsSearch — OpenHunts Search. List OpenHunts launches for the current week, a category page, trending, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/openhunts/search
func (c *Client) OpenhuntsSearch(ctx context.Context, params *OpenhuntsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["openhunts_search"], params.params(), options)
}

// OpistoProduct — Opisto Product. Extract one Opisto used part from its URL or id. Omitting region opens the French page. Pass es or it to open the same id on Spain or Italy. Credit cost: 100 credits per call.
//
// GET / POST /v2/opisto/product
func (c *Client) OpistoProduct(ctx context.Context, params *OpistoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["opisto_product"], params.params(), options)
}

// OpistoSearch — Opisto Search. Search Opisto used auto parts by keyword or search URL. Omitting region uses the French storefront. Pass es or it for Spain or Italy. Credit cost: 100 credits per call.
//
// GET / POST /v2/opisto/search
func (c *Client) OpistoSearch(ctx context.Context, params *OpistoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["opisto_search"], params.params(), options)
}

// OscaroProduct — Oscaro Product. Oscaro Product API. Fetch full auto parts product data from an Oscaro product URL. Returns pricing, brand, reference, images and availability via browser rendering and JSON-LD parsing. Credit cost: 100 credits per call.
//
// GET / POST /v2/oscaro/product
func (c *Client) OscaroProduct(ctx context.Context, params *OscaroProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["oscaro_product"], params.params(), options)
}

// OscaroSearch — Oscaro Search. Oscaro Search API. Search auto parts by keyword, search URL or category listing on oscaro.com, oscaro.es and oscaro.pt. Returns prices and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/oscaro/search
func (c *Client) OscaroSearch(ctx context.Context, params *OscaroSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["oscaro_search"], params.params(), options)
}

// OuestfranceArticle — Ouest-France Article. Read one Ouest-France story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/ouestfrance/article
func (c *Client) OuestfranceArticle(ctx context.Context, params *OuestfranceArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ouestfrance_article"], params.params(), options)
}

// OuestfranceSearch — Ouest-France Search. List Ouest-France stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/ouestfrance/search
func (c *Client) OuestfranceSearch(ctx context.Context, params *OuestfranceSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ouestfrance_search"], params.params(), options)
}

// OvokoAd — Ovoko Ad. Extract an Ovoko or RRR.lt used-part listing from its URL: price, currency, stock status, images, warranty, OEM codes, donor vehicle and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/ovoko/ad
func (c *Client) OvokoAd(ctx context.Context, params *OvokoAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ovoko_ad"], params.params(), options)
}

// OvokoSearch — Ovoko Search. Search Ovoko and RRR.lt used auto parts by OEM number or keywords from a search URL: listing SKU, URL, price, currency, OEM codes, seller, vehicle and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/ovoko/search
func (c *Client) OvokoSearch(ctx context.Context, params *OvokoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ovoko_search"], params.params(), options)
}

// OwlerCompanyInfo — Owler Company Info. Retrieve detailed company intelligence from Owler, including revenue, employee count, CEO info, competitors, funding, and industry sectors. Credit cost: 100 credits per call.
//
// GET / POST /v2/owler/company/info
func (c *Client) OwlerCompanyInfo(ctx context.Context, params *OwlerCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["owler_company_info"], params.params(), options)
}

// OwlerSearch — Owler Search. Search for companies on Owler by name or keyword, returning a list of matching companies with slugs, logos, domains, and profile URLs. Credit cost: 100 credits per call.
//
// GET / POST /v2/owler/search
func (c *Client) OwlerSearch(ctx context.Context, params *OwlerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["owler_search"], params.params(), options)
}

// PagesjaunesPageInfo — PagesJaunes Page Info. Retrieve detailed business information from a PagesJaunes page, including contact details, opening hours, services, payment methods, and SIREN number. Credit cost: 100 credits per call.
//
// GET / POST /v2/pagesjaunes/page/info
func (c *Client) PagesjaunesPageInfo(ctx context.Context, params *PagesjaunesPageInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pagesjaunes_page_info"], params.params(), options)
}

// PagesjaunesSearch — PagesJaunes Search. Search PagesJaunes for French local businesses by category and location, returning paginated results with contact details and ratings. Credit cost: 100 credits per call.
//
// GET / POST /v2/pagesjaunes/search
func (c *Client) PagesjaunesSearch(ctx context.Context, params *PagesjaunesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pagesjaunes_search"], params.params(), options)
}

// PatreonProfileInfo — Patreon Profile Info. Retrieve a Patreon creator profile with patron counts, membership tiers, campaign summary, and creator metadata. Credit cost: 100 credits per call.
//
// GET / POST /v2/patreon/profile/info
func (c *Client) PatreonProfileInfo(ctx context.Context, params *PatreonProfileInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["patreon_profile_info"], params.params(), options)
}

// PatreonSearch — Patreon Search. Search Patreon creators by keyword and retrieve campaign cards with patron counts, post counts, and profile URLs. Credit cost: 100 credits per call.
//
// GET / POST /v2/patreon/search
func (c *Client) PatreonSearch(ctx context.Context, params *PatreonSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["patreon_search"], params.params(), options)
}

// PcgamerArticle — PC Gamer Article. Read one PC Gamer story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/pcgamer/article
func (c *Client) PcgamerArticle(ctx context.Context, params *PcgamerArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pcgamer_article"], params.params(), options)
}

// PcgamerSearch — PC Gamer Search. List PC Gamer stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/pcgamer/search
func (c *Client) PcgamerSearch(ctx context.Context, params *PcgamerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pcgamer_search"], params.params(), options)
}

// PeerlistLaunch — Peerlist Launch. Fetch one Peerlist project from its URL, handle/project/slug, or a slug listed in the current Launchpad week. Credit cost: 100 credits per call.
//
// GET / POST /v2/peerlist/launch
func (c *Client) PeerlistLaunch(ctx context.Context, params *PeerlistLaunchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["peerlist_launch"], params.params(), options)
}

// PeerlistSearch — Peerlist Search. List Peerlist Launchpad projects from a week URL, a category URL, or a keyword that filters the current week. Credit cost: 100 credits per call.
//
// GET / POST /v2/peerlist/search
func (c *Client) PeerlistSearch(ctx context.Context, params *PeerlistSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["peerlist_search"], params.params(), options)
}

// PetsmartProduct — PetSmart Product. Read one PetSmart product URL, including the selected size, dollar price, flavor, and item number. Credit cost: 100 credits per call.
//
// GET / POST /v2/petsmart/product
func (c *Client) PetsmartProduct(ctx context.Context, params *PetsmartProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["petsmart_product"], params.params(), options)
}

// PetsmartSearch — PetSmart Search. Search PetSmart by keyword or search URL. Page through pet food, litter, and supplies with dollar prices. Credit cost: 100 credits per call.
//
// GET / POST /v2/petsmart/search
func (c *Client) PetsmartSearch(ctx context.Context, params *PetsmartSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["petsmart_search"], params.params(), options)
}

// PicardProduct — Picard Product. Picard Product API. Fetch full frozen food product data from a Picard URL or reference. Returns pricing, images, description, Nutri-Score, Planet-Score, breadcrumb and reviews. Credit cost: 100 credits per call.
//
// GET / POST /v2/picard/product
func (c *Client) PicardProduct(ctx context.Context, params *PicardProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["picard_product"], params.params(), options)
}

// PicardSearch — Picard Search. Picard Search API. Search frozen food listings on picard.fr by keyword or URL. Parses SFCC Search-UpdateGrid HTML; returns prices, Nutri-Score, ratings and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/picard/search
func (c *Client) PicardSearch(ctx context.Context, params *PicardSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["picard_search"], params.params(), options)
}

// PinterestUserInfo — Pinterest User Info. Access Pinterest user profiles and analytics for targeted marketing and audience insights. Credit cost: 100 credits per call.
//
// GET / POST /v2/pinterest/user/info
func (c *Client) PinterestUserInfo(ctx context.Context, params *PinterestUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pinterest_user_info"], params.params(), options)
}

// PitchbookCompanyInfo — PitchBook Company Info. Get a PitchBook company profile: overview, funding, competitors and more via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/pitchbook/company/info
func (c *Client) PitchbookCompanyInfo(ctx context.Context, params *PitchbookCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pitchbook_company_info"], params.params(), options)
}

// PitchbookSearch — PitchBook Search. Search PitchBook for companies, news and profiles by keyword or search URL via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/pitchbook/search
func (c *Client) PitchbookSearch(ctx context.Context, params *PitchbookSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pitchbook_search"], params.params(), options)
}

// PointpProduct — Point.P Product. Point.P Product API: scrape live /p/ product pages from a full URL. Get title, images, EAN, pricing, specifications, and breadcrumbs as JSON via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/pointp/product
func (c *Client) PointpProduct(ctx context.Context, params *PointpProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pointp_product"], params.params(), options)
}

// PointpSearch — Point.P Search. Point.P Search API: search by keyword or URL and get building-material listings with prices, brands, ratings, units, and pagination as JSON via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/pointp/search
func (c *Client) PointpSearch(ctx context.Context, params *PointpSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["pointp_search"], params.params(), options)
}

// PolygonArticle — Polygon Article. Read one Polygon story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/polygon/article
func (c *Client) PolygonArticle(ctx context.Context, params *PolygonArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["polygon_article"], params.params(), options)
}

// PolygonSearch — Polygon Search. List Polygon stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/polygon/search
func (c *Client) PolygonSearch(ctx context.Context, params *PolygonSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["polygon_search"], params.params(), options)
}

// PoshmarkProduct — Poshmark Product. Get one Poshmark listing from its URL or listing id. Credit cost: 100 credits per call.
//
// GET / POST /v2/poshmark/product
func (c *Client) PoshmarkProduct(ctx context.Context, params *PoshmarkProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["poshmark_product"], params.params(), options)
}

// PoshmarkSearch — Poshmark Search. List Poshmark listings for a keyword or a search URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/poshmark/search
func (c *Client) PoshmarkSearch(ctx context.Context, params *PoshmarkSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["poshmark_search"], params.params(), options)
}

// PrnewswireArticle — PR Newswire Article. Read one PR Newswire press release from its URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/prnewswire/article
func (c *Client) PrnewswireArticle(ctx context.Context, params *PrnewswireArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["prnewswire_article"], params.params(), options)
}

// PrnewswireSearch — PR Newswire Search. Search PR Newswire press releases by keyword or by a news-search URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/prnewswire/search
func (c *Client) PrnewswireSearch(ctx context.Context, params *PrnewswireSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["prnewswire_search"], params.params(), options)
}

// ProducthuntProductInfo — ProductHunt Product Info. Retrieve product data from ProductHunt, including tagline, categories, screenshots, reviews rating, and social links. Credit cost: 100 credits per call.
//
// GET / POST /v2/producthunt/product/info
func (c *Client) ProducthuntProductInfo(ctx context.Context, params *ProducthuntProductInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["producthunt_product_info"], params.params(), options)
}

// PropublicaArticle — ProPublica Article. Read one ProPublica story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/propublica/article
func (c *Client) PropublicaArticle(ctx context.Context, params *PropublicaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["propublica_article"], params.params(), options)
}

// PropublicaSearch — ProPublica Search. List ProPublica stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/propublica/search
func (c *Client) PropublicaSearch(ctx context.Context, params *PropublicaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["propublica_search"], params.params(), options)
}

// ProshopProduct — Proshop Product. Read one proshop.dk product page. Flat JSON with DKK price, EAN, specs, and stock text. Credit cost: 100 credits per call.
//
// GET / POST /v2/proshop/product
func (c *Client) ProshopProduct(ctx context.Context, params *ProshopProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["proshop_product"], params.params(), options)
}

// ProshopSearch — Proshop Search. Search proshop.dk by keyword or search URL. Returns product cards with DKK prices and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/proshop/search
func (c *Client) ProshopSearch(ctx context.Context, params *ProshopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["proshop_search"], params.params(), options)
}

// PumaProduct — Puma Product. Read a Puma product from France or the United States. Credit cost: 100 credits per call.
//
// GET / POST /v2/puma/product
func (c *Client) PumaProduct(ctx context.Context, params *PumaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["puma_product"], params.params(), options)
}

// PumaSearch — Puma Search. Search Puma in France or the United States. Credit cost: 100 credits per call.
//
// GET / POST /v2/puma/search
func (c *Client) PumaSearch(ctx context.Context, params *PumaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["puma_search"], params.params(), options)
}

// QuokaAd — Quoka Ad. Read one Quoka ad, including its price, location, date, description, images, and seller. Credit cost: 100 credits per call.
//
// GET / POST /v2/quoka/ad
func (c *Client) QuokaAd(ctx context.Context, params *QuokaAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["quoka_ad"], params.params(), options)
}

// QuokaSearch — Quoka Search. List Quoka classifieds for a keyword or a search URL, with price, location, and the date the card shows. Credit cost: 100 credits per call.
//
// GET / POST /v2/quoka/search
func (c *Client) QuokaSearch(ctx context.Context, params *QuokaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["quoka_search"], params.params(), options)
}

// RappiProduct — Rappi Product. Fetch one Rappi Mexico product, including the primary store price and the other store offers. The primary price can differ from a search card. Credit cost: 100 credits per call.
//
// GET / POST /v2/rappi/product
func (c *Client) RappiProduct(ctx context.Context, params *RappiProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rappi_product"], params.params(), options)
}

// RappiSearch — Rappi Search. Search Rappi Mexico on rappi.com.mx. The city resolves to Mexico City. Each row is one store offer, and next is null. Credit cost: 100 credits per call.
//
// GET / POST /v2/rappi/search
func (c *Client) RappiSearch(ctx context.Context, params *RappiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rappi_search"], params.params(), options)
}

// RatemyprofessorsProfessor — Rate My Professors Professor. Read one Rate My Professors profile, including difficulty and would-take-again when the page shows them. Credit cost: 200 credits per call.
//
// GET / POST /v2/ratemyprofessors/professor
func (c *Client) RatemyprofessorsProfessor(ctx context.Context, params *RatemyprofessorsProfessorParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ratemyprofessors_professor"], params.params(), options)
}

// RatemyprofessorsSearch — Rate My Professors Search. Search Rate My Professors by name. Cards include school, department, difficulty, and would-take-again when the card shows them. Credit cost: 200 credits per call.
//
// GET / POST /v2/ratemyprofessors/search
func (c *Client) RatemyprofessorsSearch(ctx context.Context, params *RatemyprofessorsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ratemyprofessors_search"], params.params(), options)
}

// RealestatecomauSearch — realestate.com.au Search. Search realestate.com.au buy, rent, or sold results. A place such as Sydney, NSW defaults to homes for sale. Each card has price, address, rooms, and a property URL. Credit cost: 200 credits per call.
//
// GET / POST /v2/realestatecomau/search
func (c *Client) RealestatecomauSearch(ctx context.Context, params *RealestatecomauSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["realestatecomau_search"], params.params(), options)
}

// RealtorProperty — Realtor Property. Extract full property details from a Realtor.com listing URL, including price, specs, photos, agents, features, and location data. Credit cost: 200 credits per call.
//
// GET / POST /v2/realtor/property
func (c *Client) RealtorProperty(ctx context.Context, params *RealtorPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["realtor_property"], params.params(), options)
}

// RealtorSearch — Realtor Search. Search Realtor.com listings from a search URL and retrieve prices, beds, baths, sqft, photos, and property metadata. Credit cost: 200 credits per call.
//
// GET / POST /v2/realtor/search
func (c *Client) RealtorSearch(ctx context.Context, params *RealtorSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["realtor_search"], params.params(), options)
}

// RedfinProperty — Redfin Property. Read one for-sale Redfin home. Pass the url from search, which already includes the market id. The response is a flat listing, the same fields as one search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/redfin/property
func (c *Client) RedfinProperty(ctx context.Context, params *RedfinPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["redfin_property"], params.params(), options)
}

// RedfinSearch — Redfin Search. Search for-sale homes on Redfin from a city, neighborhood, or county link. Each listing url includes the market id to pass to the property endpoint. Credit cost: 100 credits per call.
//
// GET / POST /v2/redfin/search
func (c *Client) RedfinSearch(ctx context.Context, params *RedfinSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["redfin_search"], params.params(), options)
}

// ReicheltProduct — Reichelt Product. Read one reichelt.de product URL, including article number, EAN, and the euro price. Credit cost: 100 credits per call.
//
// GET / POST /v2/reichelt/product
func (c *Client) ReicheltProduct(ctx context.Context, params *ReicheltProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reichelt_product"], params.params(), options)
}

// ReicheltSearch — Reichelt Search. Search reichelt.de by keyword or category. Euro prices are rebuilt from the number, including whole-euro amounts. Credit cost: 100 credits per call.
//
// GET / POST /v2/reichelt/search
func (c *Client) ReicheltSearch(ctx context.Context, params *ReicheltSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reichelt_search"], params.params(), options)
}

// ReporterreArticle — Reporterre Article. Read one Reporterre story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/reporterre/article
func (c *Client) ReporterreArticle(ctx context.Context, params *ReporterreArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reporterre_article"], params.params(), options)
}

// ReporterreSearch — Reporterre Search. List Reporterre stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/reporterre/search
func (c *Client) ReporterreSearch(ctx context.Context, params *ReporterreSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reporterre_search"], params.params(), options)
}

// RepubblicaArticle — la Repubblica Article. Read one la Repubblica story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/repubblica/article
func (c *Client) RepubblicaArticle(ctx context.Context, params *RepubblicaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["repubblica_article"], params.params(), options)
}

// RepubblicaSearch — la Repubblica Search. List la Repubblica stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/repubblica/search
func (c *Client) RepubblicaSearch(ctx context.Context, params *RepubblicaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["repubblica_search"], params.params(), options)
}

// ResponsiblestatecraftArticle — Responsible Statecraft Article. Read one Responsible Statecraft story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/responsiblestatecraft/article
func (c *Client) ResponsiblestatecraftArticle(ctx context.Context, params *ResponsiblestatecraftArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["responsiblestatecraft_article"], params.params(), options)
}

// ResponsiblestatecraftSearch — Responsible Statecraft Search. List Responsible Statecraft stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/responsiblestatecraft/search
func (c *Client) ResponsiblestatecraftSearch(ctx context.Context, params *ResponsiblestatecraftSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["responsiblestatecraft_search"], params.params(), options)
}

// RestaurantdiveArticle — Restaurant Dive Article. Read one Restaurant Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/restaurantdive/article
func (c *Client) RestaurantdiveArticle(ctx context.Context, params *RestaurantdiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["restaurantdive_article"], params.params(), options)
}

// RestaurantdiveSearch — Restaurant Dive Search. List Restaurant Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/restaurantdive/search
func (c *Client) RestaurantdiveSearch(ctx context.Context, params *RestaurantdiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["restaurantdive_search"], params.params(), options)
}

// RetaildiveArticle — Retail Dive Article. Read one Retail Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/retaildive/article
func (c *Client) RetaildiveArticle(ctx context.Context, params *RetaildiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["retaildive_article"], params.params(), options)
}

// RetaildiveSearch — Retail Dive Search. List Retail Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/retaildive/search
func (c *Client) RetaildiveSearch(ctx context.Context, params *RetaildiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["retaildive_search"], params.params(), options)
}

// ReutersArticle — Reuters Article. Fetch one Reuters story, with the headline, dates, author, and paragraphs. Credit cost: 200 credits per call.
//
// GET / POST /v2/reuters/article
func (c *Client) ReutersArticle(ctx context.Context, params *ReutersArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reuters_article"], params.params(), options)
}

// ReutersSearch — Reuters Search. List Reuters stories for a keyword or a site-search URL, with the section and the time on the card. Credit cost: 200 credits per call.
//
// GET / POST /v2/reuters/search
func (c *Client) ReutersSearch(ctx context.Context, params *ReutersSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reuters_search"], params.params(), options)
}

// ReverbProduct — Reverb Product. Reverb Product API: fetch full listing data from a Reverb URL or listing id. Returns pricing, specs, images, description and shop info via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/reverb/product
func (c *Client) ReverbProduct(ctx context.Context, params *ReverbProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reverb_product"], params.params(), options)
}

// ReverbSearch — Reverb Search. Reverb Search API: search music gear listings by keyword, query string or marketplace URL on Reverb. Returns prices, thumbnails and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/reverb/search
func (c *Client) ReverbSearch(ctx context.Context, params *ReverbSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["reverb_search"], params.params(), options)
}

// RexelProduct — Rexel Product. Get a Rexel France product page: references, EAN, descriptions, images and specs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/rexel/product
func (c *Client) RexelProduct(ctx context.Context, params *RexelProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rexel_product"], params.params(), options)
}

// RexelSearch — Rexel Search. Search Rexel France by keyword, EAN or search URL. Returns product cards and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/rexel/search
func (c *Client) RexelSearch(ctx context.Context, params *RexelSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rexel_search"], params.params(), options)
}

// RfiArticle — RFI Article. Read one RFI story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/rfi/article
func (c *Client) RfiArticle(ctx context.Context, params *RfiArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rfi_article"], params.params(), options)
}

// RfiSearch — RFI Search. List RFI stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/rfi/search
func (c *Client) RfiSearch(ctx context.Context, params *RfiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rfi_search"], params.params(), options)
}

// RightmoveProperty — Rightmove Property. Read one Rightmove property from its URL or numeric id. The response is a flat object with price, tenure, floor area, stations, and the agent. Credit cost: 200 credits per call.
//
// GET / POST /v2/rightmove/property
func (c *Client) RightmoveProperty(ctx context.Context, params *RightmovePropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rightmove_property"], params.params(), options)
}

// RightmoveSearch — Rightmove Search. Search Rightmove by a UK place name or a search URL. Each card has a numeric price, a price label rebuilt from that number, the address, the agent, and a property URL. Credit cost: 200 credits per call.
//
// GET / POST /v2/rightmove/search
func (c *Client) RightmoveSearch(ctx context.Context, params *RightmoveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rightmove_search"], params.params(), options)
}

// RockpapershotgunArticle — Rock Paper Shotgun Article. Read one Rock Paper Shotgun story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/rockpapershotgun/article
func (c *Client) RockpapershotgunArticle(ctx context.Context, params *RockpapershotgunArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rockpapershotgun_article"], params.params(), options)
}

// RockpapershotgunSearch — Rock Paper Shotgun Search. List Rock Paper Shotgun stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/rockpapershotgun/search
func (c *Client) RockpapershotgunSearch(ctx context.Context, params *RockpapershotgunSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rockpapershotgun_search"], params.params(), options)
}

// RoyalcaribbeanSearch — Royal Caribbean Search. Search Royal Caribbean cruises in a country market and return itinerary cards with the average price per person. Credit cost: 200 credits per call.
//
// GET / POST /v2/royalcaribbean/search
func (c *Client) RoyalcaribbeanSearch(ctx context.Context, params *RoyalcaribbeanSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["royalcaribbean_search"], params.params(), options)
}

// RsonlineProduct — RS Online Product. Read one RS Online UK product URL, including the RS stock number, manufacturer part, and pound price. Credit cost: 300 credits per call.
//
// GET / POST /v2/rsonline/product
func (c *Client) RsonlineProduct(ctx context.Context, params *RsonlineProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rsonline_product"], params.params(), options)
}

// RsonlineSearch — RS Online Search. Search RS Online UK by keyword or category. Pound prices keep the amount printed on the page. Credit cost: 300 credits per call.
//
// GET / POST /v2/rsonline/search
func (c *Client) RsonlineSearch(ctx context.Context, params *RsonlineSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rsonline_search"], params.params(), options)
}

// RtbfArticle — RTBF Article. Read one RTBF story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/rtbf/article
func (c *Client) RtbfArticle(ctx context.Context, params *RtbfArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rtbf_article"], params.params(), options)
}

// RtbfSearch — RTBF Search. List RTBF stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/rtbf/search
func (c *Client) RtbfSearch(ctx context.Context, params *RtbfSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rtbf_search"], params.params(), options)
}

// RtsArticle — RTS Article. Read one RTS story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/rts/article
func (c *Client) RtsArticle(ctx context.Context, params *RtsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rts_article"], params.params(), options)
}

// RtsSearch — RTS Search. List RTS stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/rts/search
func (c *Client) RtsSearch(ctx context.Context, params *RtsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rts_search"], params.params(), options)
}

// RusiArticle — RUSI Article. Read one RUSI story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/rusi/article
func (c *Client) RusiArticle(ctx context.Context, params *RusiArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rusi_article"], params.params(), options)
}

// RusiSearch — RUSI Search. List RUSI stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/rusi/search
func (c *Client) RusiSearch(ctx context.Context, params *RusiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["rusi_search"], params.params(), options)
}

// SaashubAlternatives — SaaSHub Alternatives. List the alternatives SaaSHub shows for a product. Credit cost: 100 credits per call.
//
// GET / POST /v2/saashub/alternatives
func (c *Client) SaashubAlternatives(ctx context.Context, params *SaashubAlternativesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["saashub_alternatives"], params.params(), options)
}

// SaashubProduct — SaaSHub Product. Read one SaaSHub product, including its tagline, categories, features, and screenshots. Credit cost: 100 credits per call.
//
// GET / POST /v2/saashub/product
func (c *Client) SaashubProduct(ctx context.Context, params *SaashubProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["saashub_product"], params.params(), options)
}

// SaashubSearch — SaaSHub Search. Search SaaSHub software by keyword, slug, or product URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/saashub/search
func (c *Client) SaashubSearch(ctx context.Context, params *SaashubSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["saashub_search"], params.params(), options)
}

// ScmpArticle — South China Morning Post Article. Read one South China Morning Post story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/scmp/article
func (c *Client) ScmpArticle(ctx context.Context, params *ScmpArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["scmp_article"], params.params(), options)
}

// ScmpSearch — South China Morning Post Search. List South China Morning Post stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/scmp/search
func (c *Client) ScmpSearch(ctx context.Context, params *ScmpSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["scmp_search"], params.params(), options)
}

// ScotusblogArticle — SCOTUSblog Article. Read one SCOTUSblog story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/scotusblog/article
func (c *Client) ScotusblogArticle(ctx context.Context, params *ScotusblogArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["scotusblog_article"], params.params(), options)
}

// ScotusblogSearch — SCOTUSblog Search. List SCOTUSblog stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/scotusblog/search
func (c *Client) ScotusblogSearch(ctx context.Context, params *ScotusblogSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["scotusblog_search"], params.params(), options)
}

// SecurityweekArticle — SecurityWeek Article. Read one SecurityWeek story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/securityweek/article
func (c *Client) SecurityweekArticle(ctx context.Context, params *SecurityweekArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["securityweek_article"], params.params(), options)
}

// SecurityweekSearch — SecurityWeek Search. List SecurityWeek stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/securityweek/search
func (c *Client) SecurityweekSearch(ctx context.Context, params *SecurityweekSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["securityweek_search"], params.params(), options)
}

// SeekJob — SEEK Job. Read one SEEK Australia job from its URL or numeric id. Credit cost: 200 credits per call.
//
// GET / POST /v2/seek/job
func (c *Client) SeekJob(ctx context.Context, params *SeekJobParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seek_job"], params.params(), options)
}

// SeekSearch — SEEK Search. Search SEEK Australia jobs by keyword or by a results URL. Credit cost: 200 credits per call.
//
// GET / POST /v2/seek/search
func (c *Client) SeekSearch(ctx context.Context, params *SeekSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seek_search"], params.params(), options)
}

// SeekingalphaArticle — Seeking Alpha Article. Read one Seeking Alpha story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/seekingalpha/article
func (c *Client) SeekingalphaArticle(ctx context.Context, params *SeekingalphaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seekingalpha_article"], params.params(), options)
}

// SeekingalphaSearch — Seeking Alpha Search. List Seeking Alpha stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/seekingalpha/search
func (c *Client) SeekingalphaSearch(ctx context.Context, params *SeekingalphaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seekingalpha_search"], params.params(), options)
}

// SelogerAgency — SeLoger Agency. Retrieve detailed profile information for a SeLoger real estate agency including contact details, ratings, reviews, and address. Credit cost: 300 credits per call.
//
// GET / POST /v2/seloger/agency
func (c *Client) SelogerAgency(ctx context.Context, params *SelogerAgencyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seloger_agency"], params.params(), options)
}

// SelogerAgencyRent — SeLoger Agency Rent. Retrieve paginated rental listings published by a SeLoger agency from its agency ID, profile URL or legacy numeric ID. Credit cost: 300 credits per call.
//
// GET / POST /v2/seloger/agency/rent
func (c *Client) SelogerAgencyRent(ctx context.Context, params *SelogerAgencyRentParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seloger_agency_rent"], params.params(), options)
}

// SelogerAgencySale — SeLoger Agency Sale. Retrieve paginated for-sale listings published by a SeLoger agency from its agency ID, profile URL or legacy numeric ID. Credit cost: 300 credits per call.
//
// GET / POST /v2/seloger/agency/sale
func (c *Client) SelogerAgencySale(ctx context.Context, params *SelogerAgencySaleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seloger_agency_sale"], params.params(), options)
}

// SelogerProperty — SeLoger Property. Efficiently extract detailed data from a SeLoger real estate listing including agency info, pricing, photos, description, and property criteria. Credit cost: 300 credits per call.
//
// GET / POST /v2/seloger/property
func (c *Client) SelogerProperty(ctx context.Context, params *SelogerPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seloger_property"], params.params(), options)
}

// SelogerSearch — SeLoger Search. Efficiently extract real estate listings from SeLoger search pages for market insights, property management, and investment analysis. Credit cost: 300 credits per call.
//
// GET / POST /v2/seloger/search
func (c *Client) SelogerSearch(ctx context.Context, params *SelogerSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["seloger_search"], params.params(), options)
}

// SephoraProduct — Sephora Product. Read one European Sephora product by id or product URL. Set region when you are not on the French shop. Credit cost: 200 credits per call.
//
// GET / POST /v2/sephora/product
func (c *Client) SephoraProduct(ctx context.Context, params *SephoraProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["sephora_product"], params.params(), options)
}

// SephoraSearch — Sephora Search. Search a European Sephora shop by keyword. Region defaults to France. Page through makeup and skincare cards. The US site is a different page and is not included. Credit cost: 200 credits per call.
//
// GET / POST /v2/sephora/search
func (c *Client) SephoraSearch(ctx context.Context, params *SephoraSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["sephora_search"], params.params(), options)
}

// SheinProduct — SHEIN Product. Retrieve one SHEIN product, including price, images, sizes, and recent reviews. Credit cost: 100 credits per call.
//
// GET / POST /v2/shein/product
func (c *Client) SheinProduct(ctx context.Context, params *SheinProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shein_product"], params.params(), options)
}

// SheinSearch — SHEIN Search. List SHEIN products for a keyword or a search URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/shein/search
func (c *Client) SheinSearch(ctx context.Context, params *SheinSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shein_search"], params.params(), options)
}

// ShophouzzProduct — Shophouzz Product. Retrieve full product details from Shophouzz, including title, price, variants, images, vendor, and structured metadata. Credit cost: 100 credits per call.
//
// GET / POST /v2/shophouzz/product
func (c *Client) ShophouzzProduct(ctx context.Context, params *ShophouzzProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shophouzz_product"], params.params(), options)
}

// ShopifyApps — Shopify Apps. Retrieve structured details about any Shopify App Store listing, including title, logo, screenshots, pricing plans, categories, and description. Credit cost: 100 credits per call.
//
// GET / POST /v2/shopify/apps
func (c *Client) ShopifyApps(ctx context.Context, params *ShopifyAppsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shopify_apps"], params.params(), options)
}

// ShopifyCatalog — Shopify Catalog. List products from a Shopify shop. query is the shop domain or a URL on that shop. page and limit choose the slice. Credit cost: 100 credits per call.
//
// GET / POST /v2/shopify/catalog
func (c *Client) ShopifyCatalog(ctx context.Context, params *ShopifyCatalogParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shopify_catalog"], params.params(), options)
}

// ShopifyCollections — Shopify Collections. List collections from a Shopify shop. query is the shop domain or a URL on that shop. page and limit choose the slice. Credit cost: 100 credits per call.
//
// GET / POST /v2/shopify/collections
func (c *Client) ShopifyCollections(ctx context.Context, params *ShopifyCollectionsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shopify_collections"], params.params(), options)
}

// ShopifyProduct — Shopify Product. Extract full product details from any Shopify store product page, including title, variants, pricing, images, inventory, and options. Credit cost: 100 credits per call.
//
// GET / POST /v2/shopify/product
func (c *Client) ShopifyProduct(ctx context.Context, params *ShopifyProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["shopify_product"], params.params(), options)
}

// SiArticle — Sports Illustrated Article. Read one Sports Illustrated story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/si/article
func (c *Client) SiArticle(ctx context.Context, params *SiArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["si_article"], params.params(), options)
}

// SiSearch — Sports Illustrated Search. List Sports Illustrated stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/si/search
func (c *Client) SiSearch(ctx context.Context, params *SiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["si_search"], params.params(), options)
}

// SimilarwebDomain — SimilarWeb Domain. Retrieve website traffic and engagement metrics for a domain from the public Similarweb page, including visits, bounce rate, rank, keywords, and traffic sources. Credit cost: 200 credits per call.
//
// GET / POST /v2/similarweb/domain
func (c *Client) SimilarwebDomain(ctx context.Context, params *SimilarwebDomainParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["similarweb_domain"], params.params(), options)
}

// SimilarwebSearch — Similarweb Search. Search the public Similarweb page for websites, companies, and mobile apps related to a keyword. Credit cost: 200 credits per call.
//
// GET / POST /v2/similarweb/search
func (c *Client) SimilarwebSearch(ctx context.Context, params *SimilarwebSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["similarweb_search"], params.params(), options)
}

// SkruvatProduct — Skruvat Product. One Skruvat product. query is the product URL, or a path when region is se, no, dk, or fi. The object is flat and uses the same fields as a search result. Prices stay in the shop currency. Credit cost: 200 credits per call.
//
// GET / POST /v2/skruvat/product
func (c *Client) SkruvatProduct(ctx context.Context, params *SkruvatProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["skruvat_product"], params.params(), options)
}

// SkruvatSearch — Skruvat Search. Car parts search on Skruvat. query is a keyword such as oljefilter, or a search URL. region is se, no, dk, or fi. page starts at 1. Prices stay in the shop currency. Credit cost: 200 credits per call.
//
// GET / POST /v2/skruvat/search
func (c *Client) SkruvatSearch(ctx context.Context, params *SkruvatSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["skruvat_search"], params.params(), options)
}

// SlateArticle — Slate Article. Read one Slate story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/slate/article
func (c *Client) SlateArticle(ctx context.Context, params *SlateArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["slate_article"], params.params(), options)
}

// SlateSearch — Slate Search. List Slate stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/slate/search
func (c *Client) SlateSearch(ctx context.Context, params *SlateSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["slate_search"], params.params(), options)
}

// SmhArticle — Sydney Morning Herald Article. Read one Sydney Morning Herald story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/smh/article
func (c *Client) SmhArticle(ctx context.Context, params *SmhArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["smh_article"], params.params(), options)
}

// SmhSearch — Sydney Morning Herald Search. List Sydney Morning Herald stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/smh/search
func (c *Client) SmhSearch(ctx context.Context, params *SmhSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["smh_search"], params.params(), options)
}

// SnapedaProduct — SnapEDA Product. SnapEDA Product API: fetch full part page data from a SnapEDA URL or MPN/manufacturer slug. Returns CAD models, datasheet, RoHS, distributor pricing and availability via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/snapeda/product
func (c *Client) SnapedaProduct(ctx context.Context, params *SnapedaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["snapeda_product"], params.params(), options)
}

// SnapedaSearch — SnapEDA Search. SnapEDA Search API: search electronic parts by keyword or URL on SnapMagic Search (ex-SnapEDA). Returns MPN, manufacturer, pricing, CAD availability and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/snapeda/search
func (c *Client) SnapedaSearch(ctx context.Context, params *SnapedaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["snapeda_search"], params.params(), options)
}

// SpiegelArticle — Der Spiegel Article. Read one Der Spiegel story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/spiegel/article
func (c *Client) SpiegelArticle(ctx context.Context, params *SpiegelArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["spiegel_article"], params.params(), options)
}

// SpiegelSearch — Der Spiegel Search. List Der Spiegel stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/spiegel/search
func (c *Client) SpiegelSearch(ctx context.Context, params *SpiegelSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["spiegel_search"], params.params(), options)
}

// StadiumgoodsProduct — Stadium Goods Product. Read a Stadium Goods product by handle or URL. Credit cost: 100 credits per call.
//
// GET / POST /v2/stadiumgoods/product
func (c *Client) StadiumgoodsProduct(ctx context.Context, params *StadiumgoodsProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stadiumgoods_product"], params.params(), options)
}

// StarbucksMenu — Starbucks Menu. Full Starbucks menu for one café, with the default-size price of each item. Prices use browser rendering. Credit cost: 300 credits per call.
//
// GET / POST /v2/starbucks/menu
func (c *Client) StarbucksMenu(ctx context.Context, params *StarbucksMenuParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["starbucks_menu"], params.params(), options)
}

// StarbucksProduct — Starbucks Product. One Starbucks item at one café, with a price for every size. Get the café from Search first. Prices use browser rendering. Credit cost: 300 credits per call.
//
// GET / POST /v2/starbucks/product
func (c *Client) StarbucksProduct(ctx context.Context, params *StarbucksProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["starbucks_product"], params.params(), options)
}

// StarbucksSearch — Starbucks Search. Nearest Starbucks cafés from coordinates or a store-locator URL. Returns address, hours, amenities, and the store number used by Menu and Product. Credit cost: 300 credits per call.
//
// GET / POST /v2/starbucks/search
func (c *Client) StarbucksSearch(ctx context.Context, params *StarbucksSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["starbucks_search"], params.params(), options)
}

// StatnewsArticle — STAT News Article. Read one STAT News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/statnews/article
func (c *Client) StatnewsArticle(ctx context.Context, params *StatnewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["statnews_article"], params.params(), options)
}

// StatnewsSearch — STAT News Search. List STAT News stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/statnews/search
func (c *Client) StatnewsSearch(ctx context.Context, params *StatnewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["statnews_search"], params.params(), options)
}

// Stats — Stats. Infrastructure health for an engine or endpoint over the last hour. Not scoped to your account or tenant. Enabled per account: HTTP 403 means contact support to activate it. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/stats
func (c *Client) Stats(ctx context.Context, params *StatsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stats"], params.params(), options)
}

// SteamProduct — Steam Product. Read a Steam app, including the base price and the other editions. Credit cost: 100 credits per call.
//
// GET / POST /v2/steam/product
func (c *Client) SteamProduct(ctx context.Context, params *SteamProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["steam_product"], params.params(), options)
}

// SteamSearch — Steam Search. Search the Steam store and return priced game cards. Credit cost: 100 credits per call.
//
// GET / POST /v2/steam/search
func (c *Client) SteamSearch(ctx context.Context, params *SteamSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["steam_search"], params.params(), options)
}

// StockxProduct — StockX Product. Retrieve detailed product information from StockX, including market prices, bid/ask data, size variants, and product metadata. Credit cost: 200 credits per call.
//
// GET / POST /v2/stockx/product
func (c *Client) StockxProduct(ctx context.Context, params *StockxProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stockx_product"], params.params(), options)
}

// StockxSearch — StockX Search. Search StockX for products by name, brand, SKU, or slug and receive a list of matching items with product IDs, slugs, images, and colorways. Credit cost: 200 credits per call.
//
// GET / POST /v2/stockx/search
func (c *Client) StockxSearch(ctx context.Context, params *StockxSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stockx_search"], params.params(), options)
}

// StockxTrends — StockX Trends. Retrieve trending products on StockX by category, with options to sort by featured, most active, or release date. Credit cost: 200 credits per call.
//
// GET / POST /v2/stockx/trends
func (c *Client) StockxTrends(ctx context.Context, params *StockxTrendsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stockx_trends"], params.params(), options)
}

// StraitstimesArticle — The Straits Times Article. Read one The Straits Times story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/straitstimes/article
func (c *Client) StraitstimesArticle(ctx context.Context, params *StraitstimesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["straitstimes_article"], params.params(), options)
}

// StraitstimesSearch — The Straits Times Search. List The Straits Times stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/straitstimes/search
func (c *Client) StraitstimesSearch(ctx context.Context, params *StraitstimesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["straitstimes_search"], params.params(), options)
}

// StubhubEvent — StubHub Event. Read one StubHub event from its URL or numeric id, including the lowest printed ticket price. Credit cost: 200 credits per call.
//
// GET / POST /v2/stubhub/event
func (c *Client) StubhubEvent(ctx context.Context, params *StubhubEventParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stubhub_event"], params.params(), options)
}

// StubhubSearch — StubHub Search. Search StubHub events by keyword or by a StubHub search URL. The response is the first embedded page. Credit cost: 100 credits per call.
//
// GET / POST /v2/stubhub/search
func (c *Client) StubhubSearch(ctx context.Context, params *StubhubSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["stubhub_search"], params.params(), options)
}

// SubitoAd — Subito Ad. Read one Subito ad from its URL, including price, place, and the published timestamp. Credit cost: 200 credits per call.
//
// GET / POST /v2/subito/ad
func (c *Client) SubitoAd(ctx context.Context, params *SubitoAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["subito_ad"], params.params(), options)
}

// SubitoSearch — Subito Search. List Subito classifieds for a keyword or a search URL, with price, place, and the published date. Credit cost: 200 credits per call.
//
// GET / POST /v2/subito/search
func (c *Client) SubitoSearch(ctx context.Context, params *SubitoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["subito_search"], params.params(), options)
}

// SupplychaindiveArticle — Supply Chain Dive Article. Read one Supply Chain Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/supplychaindive/article
func (c *Client) SupplychaindiveArticle(ctx context.Context, params *SupplychaindiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["supplychaindive_article"], params.params(), options)
}

// SupplychaindiveSearch — Supply Chain Dive Search. List Supply Chain Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/supplychaindive/search
func (c *Client) SupplychaindiveSearch(ctx context.Context, params *SupplychaindiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["supplychaindive_search"], params.params(), options)
}

// TaaftSearch — There's An AI For That Search. Search There's An AI For That for AI tools on a task. Credit cost: 100 credits per call.
//
// GET / POST /v2/taaft/search
func (c *Client) TaaftSearch(ctx context.Context, params *TaaftSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["taaft_search"], params.params(), options)
}

// TaaftTool — There's An AI For That Tool. Read one AI tool from There's An AI For That. Credit cost: 100 credits per call.
//
// GET / POST /v2/taaft/tool
func (c *Client) TaaftTool(ctx context.Context, params *TaaftToolParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["taaft_tool"], params.params(), options)
}

// TargetProduct — Target Product. Get a Target.com product page: price, description, images and variations via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/target/product
func (c *Client) TargetProduct(ctx context.Context, params *TargetProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["target_product"], params.params(), options)
}

// TargetSearch — Target Search. Search Target.com by keyword or search URL. Returns product cards with price, rating and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/target/search
func (c *Client) TargetSearch(ctx context.Context, params *TargetSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["target_search"], params.params(), options)
}

// TdlrLicense — TDLR License. Fetch one TDLR license by detail id or SearchResultDetail URL, including status, subtype, DBA, and notes. Credit cost: 100 credits per call.
//
// GET / POST /v2/tdlr/license
func (c *Client) TdlrLicense(ctx context.Context, params *TdlrLicenseParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tdlr_license"], params.params(), options)
}

// TdlrSearch — TDLR License Search. Search Texas TDLR licenses by name, city, county, or ZIP. license_type such as AIRREF is required for a useful search. 25 rows per page. Credit cost: 100 credits per call.
//
// GET / POST /v2/tdlr/search
func (c *Client) TdlrSearch(ctx context.Context, params *TdlrSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tdlr_search"], params.params(), options)
}

// TechcrunchArticle — TechCrunch Article. Read one TechCrunch story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/techcrunch/article
func (c *Client) TechcrunchArticle(ctx context.Context, params *TechcrunchArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["techcrunch_article"], params.params(), options)
}

// TechcrunchSearch — TechCrunch Search. List TechCrunch stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/techcrunch/search
func (c *Client) TechcrunchSearch(ctx context.Context, params *TechcrunchSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["techcrunch_search"], params.params(), options)
}

// TedNotice — TED Notice. TED notice profile: buyer, lots, deadline, value and documents (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/ted/notice
func (c *Client) TedNotice(ctx context.Context, params *TedNoticeParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ted_notice"], params.params(), options)
}

// TedSearch — TED Search. Search TED procurement notices by keyword or filters. Returns notice cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/ted/search
func (c *Client) TedSearch(ctx context.Context, params *TedSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ted_search"], params.params(), options)
}

// ThaliaProduct — Thalia Product. Read one Thalia product from its URL. You get price, author or brand, and the product details. Credit cost: 200 credits per call.
//
// GET / POST /v2/thalia/product
func (c *Client) ThaliaProduct(ctx context.Context, params *ThaliaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thalia_product"], params.params(), options)
}

// ThaliaSearch — Thalia Search. Search Thalia by keyword and page books, media, and gifts. Cards include title, price, and the product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/thalia/search
func (c *Client) ThaliaSearch(ctx context.Context, params *ThaliaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thalia_search"], params.params(), options)
}

// ThansenProduct — Thansen Product. One car part from thansen.dk. query is the full product URL. Prices stay in Danish kroner. Credit cost: 200 credits per call.
//
// GET / POST /v2/thansen/product
func (c *Client) ThansenProduct(ctx context.Context, params *ThansenProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thansen_product"], params.params(), options)
}

// ThansenSearch — Thansen Search. Car parts and accessories on thansen.dk. query is a parts keyword such as oliefilter, or a full search URL. page starts at 1. Credit cost: 200 credits per call.
//
// GET / POST /v2/thansen/search
func (c *Client) ThansenSearch(ctx context.Context, params *ThansenSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thansen_search"], params.params(), options)
}

// TheconversationArticle — The Conversation Article. Read one The Conversation story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/theconversation/article
func (c *Client) TheconversationArticle(ctx context.Context, params *TheconversationArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theconversation_article"], params.params(), options)
}

// TheconversationSearch — The Conversation Search. List The Conversation stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/theconversation/search
func (c *Client) TheconversationSearch(ctx context.Context, params *TheconversationSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theconversation_search"], params.params(), options)
}

// ThediplomatArticle — The Diplomat Article. Read one The Diplomat story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/thediplomat/article
func (c *Client) ThediplomatArticle(ctx context.Context, params *ThediplomatArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thediplomat_article"], params.params(), options)
}

// ThediplomatSearch — The Diplomat Search. List The Diplomat stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/thediplomat/search
func (c *Client) ThediplomatSearch(ctx context.Context, params *ThediplomatSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thediplomat_search"], params.params(), options)
}

// TheforkRestaurant — TheFork Restaurant. Extract a full TheFork restaurant profile from a restaurant page URL, including ratings, tags, photo gallery, opening hours, and AI review summaries via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/thefork/restaurant
func (c *Client) TheforkRestaurant(ctx context.Context, params *TheforkRestaurantParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thefork_restaurant"], params.params(), options)
}

// TheforkSearch — TheFork Search. Search TheFork restaurants from a full search or city URL and retrieve ratings, cuisine, prices, availability, review summaries, and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/thefork/search
func (c *Client) TheforkSearch(ctx context.Context, params *TheforkSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thefork_search"], params.params(), options)
}

// TheguardianArticle — The Guardian Article. Read one The Guardian story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/theguardian/article
func (c *Client) TheguardianArticle(ctx context.Context, params *TheguardianArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theguardian_article"], params.params(), options)
}

// TheguardianSearch — The Guardian Search. List The Guardian stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/theguardian/search
func (c *Client) TheguardianSearch(ctx context.Context, params *TheguardianSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theguardian_search"], params.params(), options)
}

// ThehackernewsArticle — The Hacker News Article. Read one The Hacker News story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehackernews/article
func (c *Client) ThehackernewsArticle(ctx context.Context, params *ThehackernewsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehackernews_article"], params.params(), options)
}

// ThehackernewsSearch — The Hacker News Search. List The Hacker News stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehackernews/search
func (c *Client) ThehackernewsSearch(ctx context.Context, params *ThehackernewsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehackernews_search"], params.params(), options)
}

// ThehillArticle — The Hill Article. Read one The Hill story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehill/article
func (c *Client) ThehillArticle(ctx context.Context, params *ThehillArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehill_article"], params.params(), options)
}

// ThehillSearch — The Hill Search. List The Hill stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehill/search
func (c *Client) ThehillSearch(ctx context.Context, params *ThehillSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehill_search"], params.params(), options)
}

// ThehinduArticle — The Hindu Article. Read one The Hindu story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehindu/article
func (c *Client) ThehinduArticle(ctx context.Context, params *ThehinduArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehindu_article"], params.params(), options)
}

// ThehinduSearch — The Hindu Search. List The Hindu stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/thehindu/search
func (c *Client) ThehinduSearch(ctx context.Context, params *ThehinduSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thehindu_search"], params.params(), options)
}

// TheinterceptArticle — The Intercept Article. Read one The Intercept story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/theintercept/article
func (c *Client) TheinterceptArticle(ctx context.Context, params *TheinterceptArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theintercept_article"], params.params(), options)
}

// TheinterceptSearch — The Intercept Search. List The Intercept stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/theintercept/search
func (c *Client) TheinterceptSearch(ctx context.Context, params *TheinterceptSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theintercept_search"], params.params(), options)
}

// TherealdealArticle — The Real Deal Article. Read one The Real Deal story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/therealdeal/article
func (c *Client) TherealdealArticle(ctx context.Context, params *TherealdealArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["therealdeal_article"], params.params(), options)
}

// TherealdealSearch — The Real Deal Search. List The Real Deal stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/therealdeal/search
func (c *Client) TherealdealSearch(ctx context.Context, params *TherealdealSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["therealdeal_search"], params.params(), options)
}

// TherecordArticle — The Record Article. Read one The Record story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/therecord/article
func (c *Client) TherecordArticle(ctx context.Context, params *TherecordArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["therecord_article"], params.params(), options)
}

// TherecordSearch — The Record Search. List The Record stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/therecord/search
func (c *Client) TherecordSearch(ctx context.Context, params *TherecordSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["therecord_search"], params.params(), options)
}

// ThevergeArticle — The Verge Article. Read one The Verge story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/theverge/article
func (c *Client) ThevergeArticle(ctx context.Context, params *ThevergeArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theverge_article"], params.params(), options)
}

// ThevergeSearch — The Verge Search. List The Verge stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/theverge/search
func (c *Client) ThevergeSearch(ctx context.Context, params *ThevergeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["theverge_search"], params.params(), options)
}

// ThomasnetCompany — Thomasnet Company. Get a full Thomasnet supplier profile from a company URL, including contact details, product categories, and business information. Credit cost: 300 credits per call.
//
// GET / POST /v2/thomasnet/company
func (c *Client) ThomasnetCompany(ctx context.Context, params *ThomasnetCompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thomasnet_company"], params.params(), options)
}

// ThomasnetSearch — Thomasnet Search. Search Thomasnet suppliers from a search or category URL and get company listings, filters, name suggestions, and pagination. Credit cost: 300 credits per call.
//
// GET / POST /v2/thomasnet/search
func (c *Client) ThomasnetSearch(ctx context.Context, params *ThomasnetSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["thomasnet_search"], params.params(), options)
}

// TicketmasterEvent — Ticketmaster Event. Fetch one Ticketmaster event from a slugged event URL. The slug is searched and the matching event id is returned with the venue address. Credit cost: 100 credits per call.
//
// GET / POST /v2/ticketmaster/event
func (c *Client) TicketmasterEvent(ctx context.Context, params *TicketmasterEventParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ticketmaster_event"], params.params(), options)
}

// TicketmasterSearch — Ticketmaster Search. Search Ticketmaster events by keyword. Returns event cards, including Ticketweb partner rows, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/ticketmaster/search
func (c *Client) TicketmasterSearch(ctx context.Context, params *TicketmasterSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["ticketmaster_search"], params.params(), options)
}

// TiktokPostInfo — TikTok Post. One TikTok video. query is the full video URL, /@handle/video/{id}. A profile URL belongs on /v2/tiktok/user/info. The response includes the description, author, cover, duration, music, and the counts the page publishes. Credit cost: 100 credits per call.
//
// GET / POST /v2/tiktok/post/info
func (c *Client) TiktokPostInfo(ctx context.Context, params *TiktokPostInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tiktok_post_info"], params.params(), options)
}

// TiktokUserInfo — TikTok User Info. One TikTok profile. query is a handle, @handle, or the profile URL. A video URL belongs on /v2/tiktok/post/info. A hyphen is not a handle. The response includes the name, bio, website, followers, following, likes, and video count. Credit cost: 100 credits per call.
//
// GET / POST /v2/tiktok/user/info
func (c *Client) TiktokUserInfo(ctx context.Context, params *TiktokUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tiktok_user_info"], params.params(), options)
}

// TiktoktopadsAd — TikTok Top Ads Ad. Get one TikTok Creative Center Top Ad by URL or id: creative, landing page, CTR, and engagement (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/tiktoktopads/ad
func (c *Client) TiktoktopadsAd(ctx context.Context, params *TiktoktopadsAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tiktoktopads_ad"], params.params(), options)
}

// TiktoktopadsSearch — TikTok Top Ads Search. Search TikTok Creative Center Top Ads by region, objective, period, and keyword. Returns ad cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/tiktoktopads/search
func (c *Client) TiktoktopadsSearch(ctx context.Context, params *TiktoktopadsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tiktoktopads_search"], params.params(), options)
}

// TimeArticle — Time Article. Read one Time story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/time/article
func (c *Client) TimeArticle(ctx context.Context, params *TimeArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["time_article"], params.params(), options)
}

// TimeSearch — Time Search. List Time stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/time/search
func (c *Client) TimeSearch(ctx context.Context, params *TimeSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["time_search"], params.params(), options)
}

// TimesofindiaArticle — The Times of India Article. Read one The Times of India story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/timesofindia/article
func (c *Client) TimesofindiaArticle(ctx context.Context, params *TimesofindiaArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["timesofindia_article"], params.params(), options)
}

// TimesofindiaSearch — The Times of India Search. List The Times of India stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/timesofindia/search
func (c *Client) TimesofindiaSearch(ctx context.Context, params *TimesofindiaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["timesofindia_search"], params.params(), options)
}

// TinylaunchProduct — TinyLaunch Product. Fetch one TinyLaunch launch, including description, maker, website, screenshots, and comments. Credit cost: 100 credits per call.
//
// GET / POST /v2/tinylaunch/product
func (c *Client) TinylaunchProduct(ctx context.Context, params *TinylaunchProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tinylaunch_product"], params.params(), options)
}

// TinylaunchSearch — TinyLaunch Search. List TinyLaunch launches for the current period, a past week, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/tinylaunch/search
func (c *Client) TinylaunchSearch(ctx context.Context, params *TinylaunchSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tinylaunch_search"], params.params(), options)
}

// ToriAd — Tori Ad. One Tori classified. query is the full ad URL from a search result. Credit cost: 100 credits per call.
//
// GET / POST /v2/tori/ad
func (c *Client) ToriAd(ctx context.Context, params *ToriAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tori_ad"], params.params(), options)
}

// ToriSearch — Tori Search. Tori classifieds search. query is a keyword such as pyora, or a results URL. page starts at 1. Tori, the Finnish general for-sale marketplace at /recommerce/forsale. Vehicle sections are not searched. Credit cost: 200 credits per call.
//
// GET / POST /v2/tori/search
func (c *Client) ToriSearch(ctx context.Context, params *ToriSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tori_search"], params.params(), options)
}

// TradeaplaneListing — Trade-A-Plane Listing. Read one Trade-A-Plane aircraft listing from its URL. You get the asking price, the airframe details, and the seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/tradeaplane/listing
func (c *Client) TradeaplaneListing(ctx context.Context, params *TradeaplaneListingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tradeaplane_listing"], params.params(), options)
}

// TradeaplaneSearch — Trade-A-Plane Search. Search Trade-A-Plane aircraft listings by keyword and page the results. Cards include title, price, and the listing link. Credit cost: 200 credits per call.
//
// GET / POST /v2/tradeaplane/search
func (c *Client) TradeaplaneSearch(ctx context.Context, params *TradeaplaneSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tradeaplane_search"], params.params(), options)
}

// TraderaAd — Tradera Ad. One Tradera ad. query is the full item URL from search. Credit cost: 200 credits per call.
//
// GET / POST /v2/tradera/ad
func (c *Client) TraderaAd(ctx context.Context, params *TraderaAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tradera_ad"], params.params(), options)
}

// TraderaSearch — Tradera Search. Auctions and buy-now ads on tradera.com. query is a keyword such as lampa, or a full search URL. page starts at 1 and maps to paging. Credit cost: 200 credits per call.
//
// GET / POST /v2/tradera/search
func (c *Client) TraderaSearch(ctx context.Context, params *TraderaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tradera_search"], params.params(), options)
}

// TrustpilotCompanyInfo — Trustpilot Company Info. Retrieve Trustpilot company profile data, including trust score, star rating, categories, contact info, and review response behavior. Credit cost: 100 credits per call.
//
// GET / POST /v2/trustpilot/company/info
func (c *Client) TrustpilotCompanyInfo(ctx context.Context, params *TrustpilotCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["trustpilot_company_info"], params.params(), options)
}

// TuttiAd — Tutti Ad. Read one Tutti ad, including price, location, and the published timestamp. Credit cost: 200 credits per call.
//
// GET / POST /v2/tutti/ad
func (c *Client) TuttiAd(ctx context.Context, params *TuttiAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tutti_ad"], params.params(), options)
}

// TuttiSearch — Tutti Search. List Tutti classifieds from a search URL, with price, location, and the published timestamp. Credit cost: 200 credits per call.
//
// GET / POST /v2/tutti/search
func (c *Client) TuttiSearch(ctx context.Context, params *TuttiSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tutti_search"], params.params(), options)
}

// TweedehandsAd — 2dehands Ad. Read one 2dehands ad, including its price, location, date, description, images, and seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/tweedehands/ad
func (c *Client) TweedehandsAd(ctx context.Context, params *TweedehandsAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tweedehands_ad"], params.params(), options)
}

// TweedehandsSearch — 2dehands Search. List 2dehands classifieds for a keyword or a search URL, with price, location, and the date the card shows. Credit cost: 200 credits per call.
//
// GET / POST /v2/tweedehands/search
func (c *Client) TweedehandsSearch(ctx context.Context, params *TweedehandsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["tweedehands_search"], params.params(), options)
}

// UneedAlternatives — Uneed Alternatives. List the alternatives written up on an Uneed alternatives page. Credit cost: 100 credits per call.
//
// GET / POST /v2/uneed/alternatives
func (c *Client) UneedAlternatives(ctx context.Context, params *UneedAlternativesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["uneed_alternatives"], params.params(), options)
}

// UneedProduct — Uneed Product. Retrieve one Uneed product, including its description, maker, images, and similar products. Credit cost: 100 credits per call.
//
// GET / POST /v2/uneed/product
func (c *Client) UneedProduct(ctx context.Context, params *UneedProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["uneed_product"], params.params(), options)
}

// UneedSearch — Uneed Search. List Uneed products from the daily homepage or from a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/uneed/search
func (c *Client) UneedSearch(ctx context.Context, params *UneedSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["uneed_search"], params.params(), options)
}

// UniqloProduct — Uniqlo Product. Read a Uniqlo product for the UK or France. Credit cost: 100 credits per call.
//
// GET / POST /v2/uniqlo/product
func (c *Client) UniqloProduct(ctx context.Context, params *UniqloProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["uniqlo_product"], params.params(), options)
}

// UntappdBeer — Untappd Beer. Read one Untappd beer, including ABV, IBU, and brewery. Credit cost: 200 credits per call.
//
// GET / POST /v2/untappd/beer
func (c *Client) UntappdBeer(ctx context.Context, params *UntappdBeerParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["untappd_beer"], params.params(), options)
}

// UntappdSearch — Untappd Search. Search Untappd beers by keyword. Cards include brewery, ABV, and IBU. next is null when Untappd does not expose a next page. Credit cost: 200 credits per call.
//
// GET / POST /v2/untappd/search
func (c *Client) UntappdSearch(ctx context.Context, params *UntappdSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["untappd_search"], params.params(), options)
}

// UpworkFreelancer — Upwork Freelancer. Upwork Freelancer API: fetch public freelancer profile data from a profile ID, username or URL. Returns bio, hourly rate, skills, ratings and agency info via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/upwork/freelancer
func (c *Client) UpworkFreelancer(ctx context.Context, params *UpworkFreelancerParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["upwork_freelancer"], params.params(), options)
}

// UpworkJobs — Upwork Jobs. Upwork Jobs API: search freelance job listings by skill slug or URL. Returns budgets, skills, experience level and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/upwork/jobs
func (c *Client) UpworkJobs(ctx context.Context, params *UpworkJobsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["upwork_jobs"], params.params(), options)
}

// UpworkServices — Upwork Services. Upwork Services API: browse Project Catalog listings by category slug or URL. Returns prices, product IDs and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/upwork/services
func (c *Client) UpworkServices(ctx context.Context, params *UpworkServicesParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["upwork_services"], params.params(), options)
}

// UpworkServicesInfo — Upwork Services Info. Upwork Services Info API: fetch Project Catalog product details from a product URL. Returns packages, pricing, seller, media and breadcrumbs via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/upwork/services/info
func (c *Client) UpworkServicesInfo(ctx context.Context, params *UpworkServicesInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["upwork_services_info"], params.params(), options)
}

// Usage — Usage. Retrieve real-time usage statistics and credit balance for your Piloterr account. Credit cost: 0 credits per call (free of charge).
//
// GET /v2/usage
func (c *Client) Usage(ctx context.Context, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["usage"], nil, options)
}

// UsaspendingAward — USAspending Award. Fetch one US federal award by its generated id or by a usaspending.gov award URL. Amounts are a number plus a display string. Credit cost: 100 credits per call.
//
// GET / POST /v2/usaspending/award
func (c *Client) UsaspendingAward(ctx context.Context, params *UsaspendingAwardParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["usaspending_award"], params.params(), options)
}

// UsaspendingSearch — USAspending Search. Search US federal awards by keyword. award_type selects one group: contract (default), grant, idv, or loan. Amounts are a number plus a display string. Credit cost: 100 credits per call.
//
// GET / POST /v2/usaspending/search
func (c *Client) UsaspendingSearch(ctx context.Context, params *UsaspendingSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["usaspending_search"], params.params(), options)
}

// UsatodayArticle — USA Today Article. Read one USA Today story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/usatoday/article
func (c *Client) UsatodayArticle(ctx context.Context, params *UsatodayArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["usatoday_article"], params.params(), options)
}

// UsatodaySearch — USA Today Search. List USA Today stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/usatoday/search
func (c *Client) UsatodaySearch(ctx context.Context, params *UsatodaySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["usatoday_search"], params.params(), options)
}

// UtilitydiveArticle — Utility Dive Article. Read one Utility Dive story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/utilitydive/article
func (c *Client) UtilitydiveArticle(ctx context.Context, params *UtilitydiveArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["utilitydive_article"], params.params(), options)
}

// UtilitydiveSearch — Utility Dive Search. List Utility Dive stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/utilitydive/search
func (c *Client) UtilitydiveSearch(ctx context.Context, params *UtilitydiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["utilitydive_search"], params.params(), options)
}

// V20minutesArticle — 20 Minutes Article. Read one 20 Minutes story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/20minutes/article
func (c *Client) V20minutesArticle(ctx context.Context, params *V20minutesArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["v_20minutes_article"], params.params(), options)
}

// V20minutesSearch — 20 Minutes Search. List 20 Minutes stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/20minutes/search
func (c *Client) V20minutesSearch(ctx context.Context, params *V20minutesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["v_20minutes_search"], params.params(), options)
}

// VarietyArticle — Variety Article. Read one Variety story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/variety/article
func (c *Client) VarietyArticle(ctx context.Context, params *VarietyArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["variety_article"], params.params(), options)
}

// VarietySearch — Variety Search. List Variety stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/variety/search
func (c *Client) VarietySearch(ctx context.Context, params *VarietySearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["variety_search"], params.params(), options)
}

// VerkkokauppaProduct — Verkkokauppa Product. One product on verkkokauppa.com. query is the full product URL. Prices stay in EUR. Sony WH-1000XM6 is 339 EUR, displayed 339,00, brand Sony, sku 986497, availability in stock. Credit cost: 100 credits per call.
//
// GET / POST /v2/verkkokauppa/product
func (c *Client) VerkkokauppaProduct(ctx context.Context, params *VerkkokauppaProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["verkkokauppa_product"], params.params(), options)
}

// VerkkokauppaSearch — Verkkokauppa Search. Search verkkokauppa.com. query is a keyword such as sony, or a full search URL. Prices stay in EUR. Credit cost: 100 credits per call.
//
// GET / POST /v2/verkkokauppa/search
func (c *Client) VerkkokauppaSearch(ctx context.Context, params *VerkkokauppaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["verkkokauppa_search"], params.params(), options)
}

// VestiairecollectiveProduct — Vestiaire Collective Product. Fetch one Vestiaire Collective listing by product URL. The response is a flat object with price, size, condition, and seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/vestiairecollective/product
func (c *Client) VestiairecollectiveProduct(ctx context.Context, params *VestiairecollectiveProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vestiairecollective_product"], params.params(), options)
}

// VestiairecollectiveSearch — Vestiaire Collective Search. Search Vestiaire Collective by keyword or catalog URL. Each card has brand, name, price, size, and a product link. Credit cost: 200 credits per call.
//
// GET / POST /v2/vestiairecollective/search
func (c *Client) VestiairecollectiveSearch(ctx context.Context, params *VestiairecollectiveSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vestiairecollective_search"], params.params(), options)
}

// Vg247Article — VG247 Article. Read one VG247 story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/vg247/article
func (c *Client) Vg247Article(ctx context.Context, params *Vg247ArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vg247_article"], params.params(), options)
}

// Vg247Search — VG247 Search. List VG247 stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/vg247/search
func (c *Client) Vg247Search(ctx context.Context, params *Vg247SearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vg247_search"], params.params(), options)
}

// VikingcruisesSearch — Viking Ocean Cruises Search. Search Viking ocean cruise itineraries by region or from a search URL. Each itinerary includes the route, the departure range, and the starting fare in US dollars. country, office, and currency on the URL leave the US catalog unchanged. Credit cost: 200 credits per call.
//
// GET / POST /v2/vikingcruises/search
func (c *Client) VikingcruisesSearch(ctx context.Context, params *VikingcruisesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vikingcruises_search"], params.params(), options)
}

// VintedItem — Vinted Item. Fetch a Vinted listing by item URL or numeric ID. Parses the public item page (Next.js payload), returns a normalized snake_case object with photos, attributes, shipping, pricing, and optional seller profile. Credit cost: 100 credits per call.
//
// GET / POST /v2/vinted/item
func (c *Client) VintedItem(ctx context.Context, params *VintedItemParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vinted_item"], params.params(), options)
}

// VintedSearch — Vinted Search. Search Vinted second-hand listings by keyword or catalog URL across vinted.fr, vinted.com and other domains. Returns results and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/vinted/search
func (c *Client) VintedSearch(ctx context.Context, params *VintedSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vinted_search"], params.params(), options)
}

// VintedUserInfo — Vinted User Info. Retrieve public Vinted seller profile by member URL or user ID. Returns the raw /api/v2/users/{id} object: login, photo, feedback stats, followers, verification, bundle discounts, and listing counts. Credit cost: 100 credits per call.
//
// GET / POST /v2/vinted/user/info
func (c *Client) VintedUserInfo(ctx context.Context, params *VintedUserInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vinted_user_info"], params.params(), options)
}

// VirginvoyagesSailing — Virgin Voyages Sailing. Fetch one Virgin Voyages itinerary. Returns the from-price, the ships, and every departure on that itinerary. Pass currency as USD, GBP, AUD, CAD, EUR, or NZD, or leave it empty for the visitor market. Credit cost: 100 credits per call.
//
// GET / POST /v2/virginvoyages/sailing
func (c *Client) VirginvoyagesSailing(ctx context.Context, params *VirginvoyagesSailingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["virginvoyages_sailing"], params.params(), options)
}

// VirginvoyagesSearch — Virgin Voyages Search. Search Virgin Voyages departures on the voyage planner. Each page returns 20 sailings, with the ship, dates, departure port, and the per-sailor price. A keyword such as Caribbean filters before paging. Pass currency as USD, GBP, AUD, CAD,… Credit cost: 100 credits per call.
//
// GET / POST /v2/virginvoyages/search
func (c *Client) VirginvoyagesSearch(ctx context.Context, params *VirginvoyagesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["virginvoyages_search"], params.params(), options)
}

// VivanunciosAd — Vivanuncios Ad. Read one Vivanuncios listing from its URL. Returns the price, the covered area, the address and the full listing text. Credit cost: 200 credits per call.
//
// GET / POST /v2/vivanuncios/ad
func (c *Client) VivanunciosAd(ctx context.Context, params *VivanunciosAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vivanuncios_ad"], params.params(), options)
}

// VivanunciosSearch — Vivanuncios Search. Search Vivanuncios listings by place or results URL. Returns price, location, area and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/vivanuncios/search
func (c *Client) VivanunciosSearch(ctx context.Context, params *VivanunciosSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vivanuncios_search"], params.params(), options)
}

// VivarealProperty — Viva Real Property. Read one Viva Real property from its URL. The price follows the operation of that URL, so a sale link stays a sale price. Credit cost: 100 credits per call.
//
// GET / POST /v2/vivareal/property
func (c *Client) VivarealProperty(ctx context.Context, params *VivarealPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vivareal_property"], params.params(), options)
}

// VivarealSearch — Viva Real Search. Search Viva Real by city and operation, sale or rent. Page with pagina. Development cards and 'from' prices are left out. Credit cost: 100 credits per call.
//
// GET / POST /v2/vivareal/search
func (c *Client) VivarealSearch(ctx context.Context, params *VivarealSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vivareal_search"], params.params(), options)
}

// VoxArticle — Vox Article. Read one Vox story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/vox/article
func (c *Client) VoxArticle(ctx context.Context, params *VoxArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vox_article"], params.params(), options)
}

// VoxSearch — Vox Search. List Vox stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/vox/search
func (c *Client) VoxSearch(ctx context.Context, params *VoxSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["vox_search"], params.params(), options)
}

// WallapopAd — Wallapop Ad. Read one Wallapop ad from its URL, including price, city, and the modification time the page publishes. Credit cost: 100 credits per call.
//
// GET / POST /v2/wallapop/ad
func (c *Client) WallapopAd(ctx context.Context, params *WallapopAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["wallapop_ad"], params.params(), options)
}

// WallapopSearch — Wallapop Search. List Wallapop classifieds for a keyword or a search URL, with the title, link, and price shown on each card. Credit cost: 200 credits per call.
//
// GET / POST /v2/wallapop/search
func (c *Client) WallapopSearch(ctx context.Context, params *WallapopSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["wallapop_search"], params.params(), options)
}

// WalmartProduct — Walmart Product. Walmart product by URL or item id. Returns price, specifications, images, fulfillment options, seller offers, and a review summary. Credit cost: 200 credits per call.
//
// GET / POST /v2/walmart/product
func (c *Client) WalmartProduct(ctx context.Context, params *WalmartProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["walmart_product"], params.params(), options)
}

// WalmartReviews — Walmart Reviews. Walmart reviews by item id or URL. Returns the star breakdown, highlighted reviews, mentions, and one page of customer reviews. Credit cost: 200 credits per call.
//
// GET / POST /v2/walmart/reviews
func (c *Client) WalmartReviews(ctx context.Context, params *WalmartReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["walmart_reviews"], params.params(), options)
}

// WalmartSearch — Walmart Search. Search Walmart by keyword or search URL. Returns product cards with offer price, unit price, rating, seller, shipping flags, and pagination. Credit cost: 100 credits per call.
//
// GET / POST /v2/walmart/search
func (c *Client) WalmartSearch(ctx context.Context, params *WalmartSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["walmart_search"], params.params(), options)
}

// WalmartSeller — Walmart Seller. Walmart seller by catalog id or URL. Returns the seller profile and one page of that seller's products. Credit cost: 200 credits per call.
//
// GET / POST /v2/walmart/seller
func (c *Client) WalmartSeller(ctx context.Context, params *WalmartSellerParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["walmart_seller"], params.params(), options)
}

// WalmartSuggest — Walmart Suggest. Get Walmart.com search autocomplete suggestions for a keyword via browser rendering, with optional US ZIP code localization. Credit cost: 200 credits per call.
//
// GET / POST /v2/walmart/suggest
func (c *Client) WalmartSuggest(ctx context.Context, params *WalmartSuggestParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["walmart_suggest"], params.params(), options)
}

// WarontherocksArticle — War on the Rocks Article. Read one War on the Rocks story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/warontherocks/article
func (c *Client) WarontherocksArticle(ctx context.Context, params *WarontherocksArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["warontherocks_article"], params.params(), options)
}

// WarontherocksSearch — War on the Rocks Search. List War on the Rocks stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/warontherocks/search
func (c *Client) WarontherocksSearch(ctx context.Context, params *WarontherocksSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["warontherocks_search"], params.params(), options)
}

// WashingtonpostArticle — The Washington Post Article. Read one The Washington Post story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/washingtonpost/article
func (c *Client) WashingtonpostArticle(ctx context.Context, params *WashingtonpostArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["washingtonpost_article"], params.params(), options)
}

// WashingtonpostSearch — The Washington Post Search. List The Washington Post stories from the front page, a section URL, or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/washingtonpost/search
func (c *Client) WashingtonpostSearch(ctx context.Context, params *WashingtonpostSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["washingtonpost_search"], params.params(), options)
}

// WebsiteAntibot — Website Antibot. Detect which anti-bot protection protects a website before you scrape. Get the vendor, confidence level, and matching clues from a single URL check. Credit cost: 100 credits per call.
//
// GET /v2/website/antibot
func (c *Client) WebsiteAntibot(ctx context.Context, params *WebsiteAntibotParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_antibot"], params.params(), options)
}

// WebsiteCrawler — Website Crawler. Fetch public pages with fast HTTP crawling (no JavaScript). Best first choice for static or server-rendered HTML; use Rendering or WebUnlocker when JS or anti-bot blocks you. Credit cost: 100 credits per call.
//
// GET / POST /v2/website/crawler
func (c *Client) WebsiteCrawler(ctx context.Context, params *WebsiteCrawlerParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_crawler"], params.params(), options)
}

// WebsiteEmailPhoneExtractor — Website Email Phone Extractor. Extract emails and phone numbers from websites for comprehensive contact details, including social media profiles across 12+ platforms. Credit cost: 100 credits per call.
//
// GET / POST /v2/website/email_phone_extractor
func (c *Client) WebsiteEmailPhoneExtractor(ctx context.Context, params *WebsiteEmailPhoneExtractorParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_email_phone_extractor"], params.params(), options)
}

// WebsiteRendering — Website Rendering. Render JavaScript-heavy pages in a headless browser and return post-render HTML. Use when Crawler returns empty DOM; escalate to WebUnlocker if bot protection blocks the session. Credit cost: 200 credits per call.
//
// GET / POST /v2/website/rendering
func (c *Client) WebsiteRendering(ctx context.Context, params *WebsiteRenderingParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_rendering"], params.params(), options)
}

// WebsiteScreenshot — Website Screenshot. Browser-like Screenshot API that captures webpages as PNG/JPEG/WebP or PDF for previews, QA, reporting, monitoring, and archiving no headless setup. Credit cost: 200 credits per call.
//
// GET / POST /v2/website/screenshot
func (c *Client) WebsiteScreenshot(ctx context.Context, params *WebsiteScreenshotParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_screenshot"], params.params(), options)
}

// WebsiteTechnology — Website Technology. Identify the technologies behind any website CMS, frameworks, analytics, CDN, hosting, and more, for competitive market analysis and technological insight. Credit cost: 100 credits per call.
//
// GET / POST /v2/website/technology
func (c *Client) WebsiteTechnology(ctx context.Context, params *WebsiteTechnologyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_technology"], params.params(), options)
}

// WebsiteWebunlocker — Website WebUnlocker. Bypass advanced anti-bot systems (Cloudflare, DataDome, Akamai, PerimeterX) on whitelisted domains. Combines browser rendering and unlock tooling; use after Crawler and Rendering fail. Credit cost: 300 credits per call.
//
// GET / POST /v2/website/webunlocker
func (c *Client) WebsiteWebunlocker(ctx context.Context, params *WebsiteWebunlockerParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["website_webunlocker"], params.params(), options)
}

// WeiboPostInfo — Weibo Post Info. Retrieve one public Weibo post by post id, including text, images, publish time, engagement counts, and author profile. Credit cost: 200 credits per call.
//
// GET / POST /v2/weibo/post/info
func (c *Client) WeiboPostInfo(ctx context.Context, params *WeiboPostInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["weibo_post_info"], params.params(), options)
}

// WeiboSearch — Weibo Search. Search public Weibo posts by keywords. Each post includes the author, text, publish time, engagement counts, image, and video link. Credit cost: 200 credits per call.
//
// GET / POST /v2/weibo/search
func (c *Client) WeiboSearch(ctx context.Context, params *WeiboSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["weibo_search"], params.params(), options)
}

// WelcometothejungleCompany — Welcome to the Jungle Company. Welcome to the Jungle company profile: headcount, offices, sectors and website (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/welcometothejungle/company
func (c *Client) WelcometothejungleCompany(ctx context.Context, params *WelcometothejungleCompanyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["welcometothejungle_company"], params.params(), options)
}

// WelcometothejungleSearch — Welcome to the Jungle Search. Search Welcome to the Jungle jobs. Returns offer cards and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/welcometothejungle/search
func (c *Client) WelcometothejungleSearch(ctx context.Context, params *WelcometothejungleSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["welcometothejungle_search"], params.params(), options)
}

// WellfoundCompanyInfo — Wellfound Company Info. Retrieve startup and company data from Wellfound (formerly AngelList), including description, funding, team size, hiring status, and social links. Credit cost: 100 credits per call.
//
// GET / POST /v2/wellfound/company/info
func (c *Client) WellfoundCompanyInfo(ctx context.Context, params *WellfoundCompanyInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["wellfound_company_info"], params.params(), options)
}

// WhatnotProduct — Whatnot Product. Get one Whatnot listing, including price, seller, and the created date when the page prints one. Credit cost: 100 credits per call.
//
// GET / POST /v2/whatnot/product
func (c *Client) WhatnotProduct(ctx context.Context, params *WhatnotProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["whatnot_product"], params.params(), options)
}

// WhatnotSearch — Whatnot Search. List Whatnot live shows and product listings for a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/whatnot/search
func (c *Client) WhatnotSearch(ctx context.Context, params *WhatnotSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["whatnot_search"], params.params(), options)
}

// WillhabenAd — Willhaben Ad. Read one willhaben ad, including its price, location, published date, description, images, and seller. Credit cost: 200 credits per call.
//
// GET / POST /v2/willhaben/ad
func (c *Client) WillhabenAd(ctx context.Context, params *WillhabenAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["willhaben_ad"], params.params(), options)
}

// WillhabenSearch — Willhaben Search. List willhaben classifieds for a keyword or a search URL, with price, location, and the date the card publishes. Credit cost: 200 credits per call.
//
// GET / POST /v2/willhaben/search
func (c *Client) WillhabenSearch(ctx context.Context, params *WillhabenSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["willhaben_search"], params.params(), options)
}

// WortenProduct — Worten Product. Read one Worten Portugal product from its URL. Returns the brand, the stock, the GTIN, and the printed discount. Credit cost: 200 credits per call.
//
// GET / POST /v2/worten/product
func (c *Client) WortenProduct(ctx context.Context, params *WortenProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["worten_product"], params.params(), options)
}

// WortenSearch — Worten Search. Search Worten Portugal by keyword or search URL. Returns the current price, the struck price, and the printed discount. Credit cost: 200 credits per call.
//
// GET / POST /v2/worten/search
func (c *Client) WortenSearch(ctx context.Context, params *WortenSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["worten_search"], params.params(), options)
}

// XPostInfo — X Post Info (twitter). X Post Info API: fetch public tweet data (text, likes, retweets, views, media) from a status URL or tweet ID via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/x/post/info
func (c *Client) XPostInfo(ctx context.Context, params *XPostInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["x_post_info"], params.params(), options)
}

// XProfileInfo — X Profile Info (twitter). X Profile Info API: fetch public X/Twitter profile data (bio, followers, verification, avatars) from a username or URL via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/x/profile/info
func (c *Client) XProfileInfo(ctx context.Context, params *XProfileInfoParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["x_profile_info"], params.params(), options)
}

// YahooSearch — Yahoo Search. Query Yahoo via API and retrieve structured organic results with country and language. Credit cost: 100 credits per call.
//
// GET / POST /v2/yahoo/search
func (c *Client) YahooSearch(ctx context.Context, params *YahooSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yahoo_search"], params.params(), options)
}

// YahoofinanceArticle — Yahoo Finance Article. Read one Yahoo Finance story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/yahoofinance/article
func (c *Client) YahoofinanceArticle(ctx context.Context, params *YahoofinanceArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yahoofinance_article"], params.params(), options)
}

// YahoofinanceSearch — Yahoo Finance Search. List Yahoo Finance stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/yahoofinance/search
func (c *Client) YahoofinanceSearch(ctx context.Context, params *YahoofinanceSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yahoofinance_search"], params.params(), options)
}

// YahoosportsArticle — Yahoo Sports Article. Read one Yahoo Sports story: headline, byline, timestamps, and paragraphs. Credit cost: 100 credits per call.
//
// GET / POST /v2/yahoosports/article
func (c *Client) YahoosportsArticle(ctx context.Context, params *YahoosportsArticleParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yahoosports_article"], params.params(), options)
}

// YahoosportsSearch — Yahoo Sports Search. List Yahoo Sports stories from the front page or a keyword. Credit cost: 100 credits per call.
//
// GET / POST /v2/yahoosports/search
func (c *Client) YahoosportsSearch(ctx context.Context, params *YahoosportsSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yahoosports_search"], params.params(), options)
}

// YellowpagesBusiness — Yellowpages Business. Extract a full Yellow Pages business profile from a listing URL, including phone, website, categories, and ratings via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/yellowpages/business
func (c *Client) YellowpagesBusiness(ctx context.Context, params *YellowpagesBusinessParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yellowpages_business"], params.params(), options)
}

// YellowpagesSearch — Yellowpages Search. Search Yellow Pages businesses from a full search URL and retrieve names, phones, addresses, ratings, opening hours, and pagination via browser rendering. Credit cost: 200 credits per call.
//
// GET / POST /v2/yellowpages/search
func (c *Client) YellowpagesSearch(ctx context.Context, params *YellowpagesSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yellowpages_search"], params.params(), options)
}

// YelpBusiness — Yelp Business. Fetch a Yelp business profile from a full business URL with phone, address, website, logo, hours, and claim status. Credit cost: 200 credits per call.
//
// GET / POST /v2/yelp/business
func (c *Client) YelpBusiness(ctx context.Context, params *YelpBusinessParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yelp_business"], params.params(), options)
}

// YelpReviews — Yelp Reviews. Fetch paginated Yelp reviews for a business with rating, text, author profile, reactions, and attached photos or videos. Credit cost: 200 credits per call.
//
// GET / POST /v2/yelp/reviews
func (c *Client) YelpReviews(ctx context.Context, params *YelpReviewsParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yelp_reviews"], params.params(), options)
}

// YelpSearch — Yelp Search. Search Yelp by keyword and location and retrieve paginated business cards with ratings, categories, photos, and sponsored flags. Credit cost: 200 credits per call.
//
// GET / POST /v2/yelp/search
func (c *Client) YelpSearch(ctx context.Context, params *YelpSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["yelp_search"], params.params(), options)
}

// ZalandoProduct — Zalando Product. Read a Zalando product page. The shop and the currency follow the URL host. Credit cost: 100 credits per call.
//
// GET / POST /v2/zalando/product
func (c *Client) ZalandoProduct(ctx context.Context, params *ZalandoProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zalando_product"], params.params(), options)
}

// ZalandoSearch — Zalando Search. Search a Zalando country shop. region is the host suffix (at, be, bg, ch, co.uk, cz, de, dk, ee, es, fi, fr, gr, hr, hu, ie, it, lt, lu, lv, nl, no, pl, pt, ro, se, si, sk). A keyword opens that shop. A full URL keeps its host. Credit cost: 100 credits per call.
//
// GET / POST /v2/zalando/search
func (c *Client) ZalandoSearch(ctx context.Context, params *ZalandoSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zalando_search"], params.params(), options)
}

// ZapimoveisAd — Zap Imóveis Ad. Get a full Zap Imóveis listing by URL: price, IPTU, features, coordinates, images, and publisher (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/zapimoveis/ad
func (c *Client) ZapimoveisAd(ctx context.Context, params *ZapimoveisAdParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zapimoveis_ad"], params.params(), options)
}

// ZapimoveisSearch — Zap Imóveis Search. Search Zap Imóveis listings by city or search URL. Returns prices, IPTU, condominium fees, rooms, and pagination (100 credits). Credit cost: 100 credits per call.
//
// GET / POST /v2/zapimoveis/search
func (c *Client) ZapimoveisSearch(ctx context.Context, params *ZapimoveisSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zapimoveis_search"], params.params(), options)
}

// ZazzleProduct — Zazzle Product. Fetch one Zazzle product by its product URL or by a slug that ends in the numeric product id. Credit cost: 200 credits per call.
//
// GET / POST /v2/zazzle/product
func (c *Client) ZazzleProduct(ctx context.Context, params *ZazzleProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zazzle_product"], params.params(), options)
}

// ZazzleSearch — Zazzle Search. Search Zazzle products by keyword. page maps to the pg parameter. Prices are a number plus a display string. Credit cost: 100 credits per call.
//
// GET / POST /v2/zazzle/search
func (c *Client) ZazzleSearch(ctx context.Context, params *ZazzleSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zazzle_search"], params.params(), options)
}

// ZillowProperty — Zillow Property. Extract full property details from a Zillow homedetails URL, including specs, photos, schools, tax history, and agent attribution. Credit cost: 300 credits per call.
//
// GET / POST /v2/zillow/property
func (c *Client) ZillowProperty(ctx context.Context, params *ZillowPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zillow_property"], params.params(), options)
}

// ZillowSearch — Zillow Search. Search Zillow listings from a search or map URL and retrieve prices, beds, baths, coordinates, and listing status. Credit cost: 300 credits per call.
//
// GET / POST /v2/zillow/search
func (c *Client) ZillowSearch(ctx context.Context, params *ZillowSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zillow_search"], params.params(), options)
}

// ZonapropProperty — ZonaProp Property. Read one ZonaProp listing from its URL. You get the asking price in USD or ARS, the address, and the publisher. Credit cost: 200 credits per call.
//
// GET / POST /v2/zonaprop/property
func (c *Client) ZonapropProperty(ctx context.Context, params *ZonapropPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zonaprop_property"], params.params(), options)
}

// ZonapropSearch — ZonaProp Search. Search ZonaProp for apartments or houses in an Argentine city. Page with pagina. A few featured ads can repeat. Development projects priced 'from' are left out. Credit cost: 200 credits per call.
//
// GET / POST /v2/zonaprop/search
func (c *Client) ZonapropSearch(ctx context.Context, params *ZonapropSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zonaprop_search"], params.params(), options)
}

// ZooplaProperty — Zoopla Property. Extract full property details from a Zoopla listing URL, including price, specs, photo gallery, EPC rating, coordinates, and agent data. Credit cost: 200 credits per call.
//
// GET / POST /v2/zoopla/property
func (c *Client) ZooplaProperty(ctx context.Context, params *ZooplaPropertyParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zoopla_property"], params.params(), options)
}

// ZooplaSearch — Zoopla Search. Search Zoopla listings from a search URL and retrieve prices, specs, photos, agency info, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/zoopla/search
func (c *Client) ZooplaSearch(ctx context.Context, params *ZooplaSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zoopla_search"], params.params(), options)
}

// ZooplusProduct — Zooplus Product. Read one Zooplus product by id or URL, in the region of that shop. Variants keep their own price and EAN. Credit cost: 100 credits per call.
//
// GET / POST /v2/zooplus/product
func (c *Client) ZooplusProduct(ctx context.Context, params *ZooplusProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zooplus_product"], params.params(), options)
}

// ZooplusSearch — Zooplus Search. Search a Zooplus country shop by keyword. Region defaults to France. Page through food, litter, and accessory cards with local prices. Credit cost: 100 credits per call.
//
// GET / POST /v2/zooplus/search
func (c *Client) ZooplusSearch(ctx context.Context, params *ZooplusSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zooplus_search"], params.params(), options)
}

// ZoroProduct — Zoro Product. Get a Zoro product page: title, brand, USD price, Zoro number, manufacturer number, images, and specifications. Credit cost: 200 credits per call.
//
// GET / POST /v2/zoro/product
func (c *Client) ZoroProduct(ctx context.Context, params *ZoroProductParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zoro_product"], params.params(), options)
}

// ZoroSearch — Zoro Search. Search Zoro by keyword or category URL. Returns product cards with USD price, brand, Zoro number, and pagination. Credit cost: 200 credits per call.
//
// GET / POST /v2/zoro/search
func (c *Client) ZoroSearch(ctx context.Context, params *ZoroSearchParams, options ...RequestOption) (*Response, error) {
	return c.call(ctx, endpoints["zoro_search"], params.params(), options)
}

// endpoints lists every documented operation by its snake_case name.
var endpoints = map[string]endpoint{
	"abcnetau_article":              {path: "/v2/abcnetau/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"abcnetau_search":               {path: "/v2/abcnetau/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"aboutyou_product":              {path: "/v2/aboutyou/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aboutyou_search":               {path: "/v2/aboutyou/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"action_product":                {path: "/v2/action/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"action_search":                 {path: "/v2/action/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"actuenvironnement_article":     {path: "/v2/actuenvironnement/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"actuenvironnement_search":      {path: "/v2/actuenvironnement/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"adidas_product":                {path: "/v2/adidas/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"adidas_search":                 {path: "/v2/adidas/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aeromotors_product":            {path: "/v2/aeromotors/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aeromotors_search":             {path: "/v2/aeromotors/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aida_search":                   {path: "/v2/aida/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"aldi_product":                  {path: "/v2/aldi/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aldi_search":                   {path: "/v2/aldi/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"alibaba_product":               {path: "/v2/alibaba/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"alibaba_search":                {path: "/v2/alibaba/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aliexpress_product":            {path: "/v2/aliexpress/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aliexpress_product_reviews":    {path: "/v2/aliexpress/product/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aliexpress_search":             {path: "/v2/aliexpress/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aliexpress_store_product":      {path: "/v2/aliexpress/store/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aljazeera_article":             {path: "/v2/aljazeera/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"aljazeera_search":              {path: "/v2/aljazeera/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"allegro_product":               {path: "/v2/allegro/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"allegro_search":                {path: "/v2/allegro/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"almonitor_article":             {path: "/v2/almonitor/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"almonitor_search":              {path: "/v2/almonitor/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"amazon_product":                {path: "/v2/amazon/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"amazon_product_offer":          {path: "/v2/amazon/product/offer", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"amazon_search":                 {path: "/v2/amazon/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"apartments_property":           {path: "/v2/apartments/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"apartments_search":             {path: "/v2/apartments/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"apotea_product":                {path: "/v2/apotea/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"apotea_search":                 {path: "/v2/apotea/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"argenprop_property":            {path: "/v2/argenprop/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"argenprop_search":              {path: "/v2/argenprop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"argos_product":                 {path: "/v2/argos/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"argos_search":                  {path: "/v2/argos/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"arstechnica_article":           {path: "/v2/arstechnica/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"arstechnica_search":            {path: "/v2/arstechnica/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"arxiv_paper":                   {path: "/v2/arxiv/paper", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"arxiv_search":                  {path: "/v2/arxiv/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"asahi_article":                 {path: "/v2/asahi/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"asahi_search":                  {path: "/v2/asahi/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"asos_product":                  {path: "/v2/asos/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"asos_search":                   {path: "/v2/asos/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"auchan_product":                {path: "/v2/auchan/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"auchan_search":                 {path: "/v2/auchan/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autoblog_article":              {path: "/v2/autoblog/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autoblog_search":               {path: "/v2/autoblog/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"autodoc_product":               {path: "/v2/autodoc/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autodoc_product_related":       {path: "/v2/autodoc/product/related", methods: []string{"GET", "POST"}, json: true, required: []string{"query", "maker_id", "vehicle_type", "maker_name", "product_id"}},
	"autodoc_search":                {path: "/v2/autodoc/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autoeurope_result":             {path: "/v2/autoeurope/result", methods: []string{"GET", "POST"}, json: true, required: []string{"offer_id", "pickup", "pickup_date", "dropoff_date"}},
	"autoeurope_search":             {path: "/v2/autoeurope/search", methods: []string{"GET", "POST"}, json: true, required: []string{"pickup", "pickup_date", "dropoff_date"}},
	"autoscout24_ad":                {path: "/v2/autoscout24/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autoscout24_search":            {path: "/v2/autoscout24/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autotrader_ad":                 {path: "/v2/autotrader/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"autotrader_search":             {path: "/v2/autotrader/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bbc_article":                   {path: "/v2/bbc/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bbc_search":                    {path: "/v2/bbc/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bellingcat_article":            {path: "/v2/bellingcat/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bellingcat_search":             {path: "/v2/bellingcat/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"benzinga_article":              {path: "/v2/benzinga/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"benzinga_search":               {path: "/v2/benzinga/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bestbuy_product":               {path: "/v2/bestbuy/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bestbuy_product_reviews":       {path: "/v2/bestbuy/product/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bestbuy_search":                {path: "/v2/bestbuy/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"betalist_search":               {path: "/v2/betalist/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"betalist_startup":              {path: "/v2/betalist/startup", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bfmtv_article":                 {path: "/v2/bfmtv/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bfmtv_search":                  {path: "/v2/bfmtv/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bhphotovideo_product":          {path: "/v2/bhphotovideo/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bhphotovideo_search":           {path: "/v2/bhphotovideo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bigmat_product":                {path: "/v2/bigmat/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bigmat_search":                 {path: "/v2/bigmat/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bild_article":                  {path: "/v2/bild/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bild_search":                   {path: "/v2/bild/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"billboard_article":             {path: "/v2/billboard/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"billboard_search":              {path: "/v2/billboard/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bing_search":                   {path: "/v2/bing/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"biopharmadive_article":         {path: "/v2/biopharmadive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"biopharmadive_search":          {path: "/v2/biopharmadive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bitiba_product":                {path: "/v2/bitiba/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bitiba_search":                 {path: "/v2/bitiba/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bland_ad":                      {path: "/v2/bland/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bland_search":                  {path: "/v2/bland/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bleacherreport_article":        {path: "/v2/bleacherreport/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bleacherreport_search":         {path: "/v2/bleacherreport/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bleepingcomputer_article":      {path: "/v2/bleepingcomputer/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bleepingcomputer_search":       {path: "/v2/bleepingcomputer/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"blocket_ad":                    {path: "/v2/blocket/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"blocket_search":                {path: "/v2/blocket/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bol_product":                   {path: "/v2/bol/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bol_search":                    {path: "/v2/bol/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_attraction_info":       {path: "/v2/booking/attraction/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_attraction_search":     {path: "/v2/booking/attraction/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_car_search":            {path: "/v2/booking/car/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_destination_countries": {path: "/v2/booking/destination/countries", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"booking_destination_info":      {path: "/v2/booking/destination/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_flight_search":         {path: "/v2/booking/flight/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_hotel_info":            {path: "/v2/booking/hotel/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_hotel_reviews":         {path: "/v2/booking/hotel/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_hotel_search":          {path: "/v2/booking/hotel/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"booking_location_search":       {path: "/v2/booking/location/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"boulanger_product":             {path: "/v2/boulanger/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"boulanger_search":              {path: "/v2/boulanger/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"boursier_article":              {path: "/v2/boursier/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"boursier_search":               {path: "/v2/boursier/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"boursorama_article":            {path: "/v2/boursorama/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"boursorama_search":             {path: "/v2/boursorama/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"brave_search":                  {path: "/v2/brave/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"breakingdefense_article":       {path: "/v2/breakingdefense/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"breakingdefense_search":        {path: "/v2/breakingdefense/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"bricklink_product":             {path: "/v2/bricklink/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bricklink_search":              {path: "/v2/bricklink/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"brickwatch_search":             {path: "/v2/brickwatch/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"brickwatch_set":                {path: "/v2/brickwatch/set", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bricodepot_product":            {path: "/v2/bricodepot/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bricodepot_search":             {path: "/v2/bricodepot/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bricorama_product":             {path: "/v2/bricorama/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"bricorama_search":              {path: "/v2/bricorama/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"businessinsider_article":       {path: "/v2/businessinsider/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"businessinsider_search":        {path: "/v2/businessinsider/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"canarymedia_article":           {path: "/v2/canarymedia/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"canarymedia_search":            {path: "/v2/canarymedia/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"capital_article":               {path: "/v2/capital/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"capital_search":                {path: "/v2/capital/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"capterra_reviews":              {path: "/v2/capterra/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"capterra_search":               {path: "/v2/capterra/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"carnival_search":               {path: "/v2/carnival/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"carrefour_product":             {path: "/v2/carrefour/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"carrefour_search":              {path: "/v2/carrefour/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"carrefour_suggest":             {path: "/v2/carrefour/suggest", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"castorama_product":             {path: "/v2/castorama/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"castorama_search":              {path: "/v2/castorama/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cbsnews_article":               {path: "/v2/cbsnews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cbsnews_search":                {path: "/v2/cbsnews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cbssports_article":             {path: "/v2/cbssports/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cbssports_search":              {path: "/v2/cbssports/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cdiscount_product":             {path: "/v2/cdiscount/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cdiscount_product_offer":       {path: "/v2/cdiscount/product/offer", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cdiscount_search":              {path: "/v2/cdiscount/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"celebritycruises_search":       {path: "/v2/celebritycruises/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"centris_property":              {path: "/v2/centris/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"centris_search":                {path: "/v2/centris/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cfnewsimmo_article":            {path: "/v2/cfnewsimmo/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cfnewsimmo_search":             {path: "/v2/cfnewsimmo/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cfodive_article":               {path: "/v2/cfodive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cfodive_search":                {path: "/v2/cfodive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"challenges_article":            {path: "/v2/challenges/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"challenges_search":             {path: "/v2/challenges/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"chewy_product":                 {path: "/v2/chewy/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"chewy_search":                  {path: "/v2/chewy/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"chrono24_product":              {path: "/v2/chrono24/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"chrono24_search":               {path: "/v2/chrono24/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"clarin_article":                {path: "/v2/clarin/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"clarin_search":                 {path: "/v2/clarin/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"clearedjobs_job":               {path: "/v2/clearedjobs/job", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"clearedjobs_search":            {path: "/v2/clearedjobs/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"climatehome_article":           {path: "/v2/climatehome/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"climatehome_search":            {path: "/v2/climatehome/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cna_article":                   {path: "/v2/cna/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cna_search":                    {path: "/v2/cna/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cnbc_article":                  {path: "/v2/cnbc/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cnbc_search":                   {path: "/v2/cnbc/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cnn_article":                   {path: "/v2/cnn/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cnn_search":                    {path: "/v2/cnn/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cointelegraph_article":         {path: "/v2/cointelegraph/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cointelegraph_search":          {path: "/v2/cointelegraph/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"company":                       {path: "/v2/company", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"coolblue_product":              {path: "/v2/coolblue/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"coolblue_search":               {path: "/v2/coolblue/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"coolshop_product":              {path: "/v2/coolshop/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"coolshop_search":               {path: "/v2/coolshop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"copart_lot":                    {path: "/v2/copart/lot", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"copart_search":                 {path: "/v2/copart/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"corriere_article":              {path: "/v2/corriere/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"corriere_search":               {path: "/v2/corriere/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"costacrociere_search":          {path: "/v2/costacrociere/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"costco_product":                {path: "/v2/costco/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"costco_search":                 {path: "/v2/costco/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"courthousenews_article":        {path: "/v2/courthousenews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"courthousenews_search":         {path: "/v2/courthousenews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"craigslist_ad":                 {path: "/v2/craigslist/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"craigslist_search":             {path: "/v2/craigslist/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"crunchbase_company_info":       {path: "/v2/crunchbase/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"crunchbase_event":              {path: "/v2/crunchbase/event", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"crunchbase_funding_round":      {path: "/v2/crunchbase/funding_round", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"crunchbase_funding_rounds":     {path: "/v2/crunchbase/funding_rounds", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"crunchbase_people_info":        {path: "/v2/crunchbase/people/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"crunchbase_search":             {path: "/v2/crunchbase/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cultura_product":               {path: "/v2/cultura/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cultura_search":                {path: "/v2/cultura/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cyberscoop_article":            {path: "/v2/cyberscoop/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cyberscoop_search":             {path: "/v2/cyberscoop/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"cybersecuritydive_article":     {path: "/v2/cybersecuritydive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"cybersecuritydive_search":      {path: "/v2/cybersecuritydive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"daft_property":                 {path: "/v2/daft/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"daft_search":                   {path: "/v2/daft/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dailydev_post":                 {path: "/v2/dailydev/post", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dailydev_search":               {path: "/v2/dailydev/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dailymaverick_article":         {path: "/v2/dailymaverick/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dailymaverick_search":          {path: "/v2/dailymaverick/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"darkreading_article":           {path: "/v2/darkreading/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"darkreading_search":            {path: "/v2/darkreading/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"darty_product":                 {path: "/v2/darty/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"darty_search":                  {path: "/v2/darty/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"datasets_linkedin_company":     {path: "/v2/datasets/linkedin/company", methods: []string{"POST"}, json: true, required: []string{}},
	"dba_ad":                        {path: "/v2/dba/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dba_search":                    {path: "/v2/dba/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"deadline_article":              {path: "/v2/deadline/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"deadline_search":               {path: "/v2/deadline/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"dealseek_deal":                 {path: "/v2/dealseek/deal", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dealseek_search":               {path: "/v2/dealseek/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"decathlon_product":             {path: "/v2/decathlon/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"decathlon_search":              {path: "/v2/decathlon/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"decrypt_article":               {path: "/v2/decrypt/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"decrypt_search":                {path: "/v2/decrypt/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"defensenews_article":           {path: "/v2/defensenews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"defensenews_search":            {path: "/v2/defensenews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"democracynow_article":          {path: "/v2/democracynow/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"democracynow_search":           {path: "/v2/democracynow/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"depop_product":                 {path: "/v2/depop/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"depop_search":                  {path: "/v2/depop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"despegar_ad":                   {path: "/v2/despegar/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"despegar_flight_search":        {path: "/v2/despegar/flight/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"despegar_hotel_rooms":          {path: "/v2/despegar/hotel/rooms", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"despegar_location_search":      {path: "/v2/despegar/location/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"despegar_search":               {path: "/v2/despegar/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"devhunt_product":               {path: "/v2/devhunt/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"devhunt_search":                {path: "/v2/devhunt/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"digikey_product":               {path: "/v2/digikey/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"digikey_search":                {path: "/v2/digikey/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"dior_product":                  {path: "/v2/dior/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"doaj_article":                  {path: "/v2/doaj/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"doaj_journal":                  {path: "/v2/doaj/journal", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"doaj_search":                   {path: "/v2/doaj/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"domain_dnsbl":                  {path: "/v2/domain/dnsbl", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"domain_malicious":              {path: "/v2/domain/malicious", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"domain_whois":                  {path: "/v2/domain/whois", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"domaincomau_property":          {path: "/v2/domaincomau/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"domaincomau_search":            {path: "/v2/domaincomau/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"donedeal_ad":                   {path: "/v2/donedeal/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"donedeal_search":               {path: "/v2/donedeal/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"duckduckgo_search":             {path: "/v2/duckduckgo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"e360_article":                  {path: "/v2/e360/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"e360_search":                   {path: "/v2/e360/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"ebay_product":                  {path: "/v2/ebay/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ebay_search":                   {path: "/v2/ebay/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elcorteingles_product":         {path: "/v2/elcorteingles/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elcorteingles_search":          {path: "/v2/elcorteingles/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eleclerc_product":              {path: "/v2/eleclerc/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eleclerc_search":               {path: "/v2/eleclerc/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eleclerc_suggest":              {path: "/v2/eleclerc/suggest", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"electrek_article":              {path: "/v2/electrek/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"electrek_search":               {path: "/v2/electrek/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"elkjop_product":                {path: "/v2/elkjop/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elkjop_search":                 {path: "/v2/elkjop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elko_product":                  {path: "/v2/elko/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elko_search":                   {path: "/v2/elko/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elmundo_article":               {path: "/v2/elmundo/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elmundo_search":                {path: "/v2/elmundo/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"elpais_article":                {path: "/v2/elpais/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"elpais_search":                 {path: "/v2/elpais/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"email_analyzes":                {path: "/v2/email/analyzes", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"email_finder":                  {path: "/v2/email/finder", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"email_verify":                  {path: "/v2/email/verify", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"endclothing_product":           {path: "/v2/endclothing/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"endclothing_search":            {path: "/v2/endclothing/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"endpoints_article":             {path: "/v2/endpoints/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"endpoints_search":              {path: "/v2/endpoints/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"epicgames_product":             {path: "/v2/epicgames/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"epicgames_search":              {path: "/v2/epicgames/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"etsy_listing":                  {path: "/v2/etsy/listing", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"etsy_search":                   {path: "/v2/etsy/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eurogamer_article":             {path: "/v2/eurogamer/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eurogamer_search":              {path: "/v2/eurogamer/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"euronews_article":              {path: "/v2/euronews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"euronews_search":               {path: "/v2/euronews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"europages_company":             {path: "/v2/europages/company", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"europages_search":              {path: "/v2/europages/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eventbrite_event":              {path: "/v2/eventbrite/event", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"eventbrite_search":             {path: "/v2/eventbrite/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"expedia_ad":                    {path: "/v2/expedia/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"expedia_flight":                {path: "/v2/expedia/flight", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"expedia_search":                {path: "/v2/expedia/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fashionphile_product":          {path: "/v2/fashionphile/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fashionphile_search":           {path: "/v2/fashionphile/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fastcompany_article":           {path: "/v2/fastcompany/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fastcompany_search":            {path: "/v2/fastcompany/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"faz_article":                   {path: "/v2/faz/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"faz_search":                    {path: "/v2/faz/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"fazier_product":                {path: "/v2/fazier/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fazier_search":                 {path: "/v2/fazier/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"feedback":                      {path: "/v2/feedback", methods: []string{"POST"}, json: true, required: []string{"message"}},
	"fiercepharma_article":          {path: "/v2/fiercepharma/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fiercepharma_search":           {path: "/v2/fiercepharma/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"finder_chewy_products":         {path: "/v2/finder/chewy-products", methods: []string{"GET"}, json: true, required: []string{}},
	"finder_eleclerc_stores":        {path: "/v2/finder/eleclerc-stores", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_google_countries":       {path: "/v2/finder/google-countries", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_google_languages":       {path: "/v2/finder/google-languages", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_google_locations":       {path: "/v2/finder/google-locations", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_leroymerlin_products":   {path: "/v2/finder/leroymerlin-products", methods: []string{"GET"}, json: true, required: []string{}},
	"finder_leroymerlin_stores":     {path: "/v2/finder/leroymerlin-stores", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_linkedin_industries":    {path: "/v2/finder/linkedin-industries", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finder_mrbricolage_stores":     {path: "/v2/finder/mrbricolage-stores", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"finn_ad":                       {path: "/v2/finn/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"finn_search":                   {path: "/v2/finn/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fiverr_profile_info":           {path: "/v2/fiverr/profile/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fiverr_search":                 {path: "/v2/fiverr/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"flipkart_product":              {path: "/v2/flipkart/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"flipkart_search":               {path: "/v2/flipkart/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fnac_product":                  {path: "/v2/fnac/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fnac_search":                   {path: "/v2/fnac/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"folha_article":                 {path: "/v2/folha/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"folha_search":                  {path: "/v2/folha/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"forbes_article":                {path: "/v2/forbes/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"forbes_search":                 {path: "/v2/forbes/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"foreignpolicy_article":         {path: "/v2/foreignpolicy/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"foreignpolicy_search":          {path: "/v2/foreignpolicy/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"forever21_product":             {path: "/v2/forever21/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fortune_article":               {path: "/v2/fortune/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fortune_search":                {path: "/v2/fortune/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"fotocasa_ad":                   {path: "/v2/fotocasa/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fotocasa_search":               {path: "/v2/fotocasa/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"foxnews_article":               {path: "/v2/foxnews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"foxnews_search":                {path: "/v2/foxnews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"france24_article":              {path: "/v2/france24/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"france24_search":               {path: "/v2/france24/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"franceinfo_article":            {path: "/v2/franceinfo/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"franceinfo_search":             {path: "/v2/franceinfo/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"franchisedirect_franchise":     {path: "/v2/franchisedirect/franchise", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"franchisedirect_search":        {path: "/v2/franchisedirect/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"freightwaves_article":          {path: "/v2/freightwaves/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"freightwaves_search":           {path: "/v2/freightwaves/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"fressnapf_product":             {path: "/v2/fressnapf/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fressnapf_search":              {path: "/v2/fressnapf/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fromjapan_auction":             {path: "/v2/fromjapan/auction", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"fromjapan_search":              {path: "/v2/fromjapan/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"funda_property":                {path: "/v2/funda/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"funda_search":                  {path: "/v2/funda/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"g2_product_info":               {path: "/v2/g2/product/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"gamekult_article":              {path: "/v2/gamekult/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"gamekult_search":               {path: "/v2/gamekult/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"github_user_info":              {path: "/v2/github/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"glassdoor_company_info":        {path: "/v2/glassdoor/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"glassdoor_company_search":      {path: "/v2/glassdoor/company/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"glassdoor_job_info":            {path: "/v2/glassdoor/job/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"glassdoor_job_search":          {path: "/v2/glassdoor/job/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"globeandmail_article":          {path: "/v2/globeandmail/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"globeandmail_search":           {path: "/v2/globeandmail/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"globest_article":               {path: "/v2/globest/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"globest_search":                {path: "/v2/globest/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"goat_prices":                   {path: "/v2/goat/prices", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"goat_product":                  {path: "/v2/goat/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"goat_search":                   {path: "/v2/goat/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"goat_trends":                   {path: "/v2/goat/trends", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"goodreads_book":                {path: "/v2/goodreads/book", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"goodreads_search":              {path: "/v2/goodreads/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_images":                 {path: "/v2/google/images", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_jobs":                   {path: "/v2/google/jobs", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_maps":                   {path: "/v2/google/maps", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_news":                   {path: "/v2/google/news", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_search":                 {path: "/v2/google/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_search_ai":              {path: "/v2/google/search/ai", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_search_autocomplete":    {path: "/v2/google/search/autocomplete", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_shopping":               {path: "/v2/google/shopping", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"google_videos":                 {path: "/v2/google/videos", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"googleadstransparency_ad":      {path: "/v2/googleadstransparency/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"googleadstransparency_search":  {path: "/v2/googleadstransparency/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"grainger_product":              {path: "/v2/grainger/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"grainger_search":               {path: "/v2/grainger/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"greenhouse_job":                {path: "/v2/greenhouse/job", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"greenhouse_search":             {path: "/v2/greenhouse/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"grist_article":                 {path: "/v2/grist/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"grist_search":                  {path: "/v2/grist/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"grocerydive_article":           {path: "/v2/grocerydive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"grocerydive_search":            {path: "/v2/grocerydive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"gsaelibrary_contract":          {path: "/v2/gsaelibrary/contract", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"gsaelibrary_search":            {path: "/v2/gsaelibrary/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"guloggratis_ad":                {path: "/v2/guloggratis/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"guloggratis_search":            {path: "/v2/guloggratis/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"gumtree_ad":                    {path: "/v2/gumtree/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"gumtree_search":                {path: "/v2/gumtree/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"haaretz_article":               {path: "/v2/haaretz/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"haaretz_search":                {path: "/v2/haaretz/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"hackernews_item":               {path: "/v2/hackernews/item", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hackernews_search":             {path: "/v2/hackernews/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hackernews_user":               {path: "/v2/hackernews/user", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"healthcaredive_article":        {path: "/v2/healthcaredive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"healthcaredive_search":         {path: "/v2/healthcaredive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"hermes_product":                {path: "/v2/hermes/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hindustantimes_article":        {path: "/v2/hindustantimes/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hindustantimes_search":         {path: "/v2/hindustantimes/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"hm_product":                    {path: "/v2/hm/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hm_search":                     {path: "/v2/hm/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hollywoodreporter_article":     {path: "/v2/hollywoodreporter/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hollywoodreporter_search":      {path: "/v2/hollywoodreporter/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"homestra_ad":                   {path: "/v2/homestra/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"homestra_search":               {path: "/v2/homestra/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"housingwire_article":           {path: "/v2/housingwire/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"housingwire_search":            {path: "/v2/housingwire/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"hrdive_article":                {path: "/v2/hrdive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"hrdive_search":                 {path: "/v2/hrdive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"huffpost_article":              {path: "/v2/huffpost/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"huffpost_search":               {path: "/v2/huffpost/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"huggingface_model":             {path: "/v2/huggingface/model", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"huggingface_search":            {path: "/v2/huggingface/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"huuto_ad":                      {path: "/v2/huuto/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"huuto_search":                  {path: "/v2/huuto/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"idealista_property":            {path: "/v2/idealista/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"idealista_provinces":           {path: "/v2/idealista/provinces", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"idealista_search":              {path: "/v2/idealista/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"idealo_product":                {path: "/v2/idealo/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"idealo_search":                 {path: "/v2/idealo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ign_article":                   {path: "/v2/ign/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ign_search":                    {path: "/v2/ign/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"ikea_product":                  {path: "/v2/ikea/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ikea_search":                   {path: "/v2/ikea/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"immobilienscout24_property":    {path: "/v2/immobilienscout24/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"immobilienscout24_search":      {path: "/v2/immobilienscout24/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"immoscout24ch_search":          {path: "/v2/immoscout24ch/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"immowelt_property":             {path: "/v2/immowelt/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"immowelt_search":               {path: "/v2/immowelt/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"imoveisweb_property":           {path: "/v2/imoveisweb/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"imoveisweb_search":             {path: "/v2/imoveisweb/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indeed_company_info":           {path: "/v2/indeed/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indeed_company_search":         {path: "/v2/indeed/company/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indeed_job_info":               {path: "/v2/indeed/job/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indeed_job_salary":             {path: "/v2/indeed/job/salary", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indeed_job_search":             {path: "/v2/indeed/job/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"independent_article":           {path: "/v2/independent/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"independent_search":            {path: "/v2/independent/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"indiehackers_product":          {path: "/v2/indiehackers/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"indiehackers_search":           {path: "/v2/indiehackers/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inet_product":                  {path: "/v2/inet/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inet_search":                   {path: "/v2/inet/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inkstick_article":              {path: "/v2/inkstick/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inkstick_search":               {path: "/v2/inkstick/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"inman_article":                 {path: "/v2/inman/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inman_search":                  {path: "/v2/inman/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"inmuebles24_ad":                {path: "/v2/inmuebles24/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"inmuebles24_search":            {path: "/v2/inmuebles24/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"insideclimatenews_article":     {path: "/v2/insideclimatenews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"insideclimatenews_search":      {path: "/v2/insideclimatenews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"instagram_post_info":           {path: "/v2/instagram/post/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"instagram_user_info":           {path: "/v2/instagram/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"intermarche_product":           {path: "/v2/intermarche/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query", "shop_id"}},
	"intermarche_search":            {path: "/v2/intermarche/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query", "shop_id"}},
	"intersport_product":            {path: "/v2/intersport/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"intersport_search":             {path: "/v2/intersport/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jamesedition_property":         {path: "/v2/jamesedition/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jamesedition_search":           {path: "/v2/jamesedition/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jeuneafrique_article":          {path: "/v2/jeuneafrique/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jeuneafrique_search":           {path: "/v2/jeuneafrique/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"jeuxvideo_article":             {path: "/v2/jeuxvideo/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jeuxvideo_search":              {path: "/v2/jeuxvideo/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"jobs":                          {path: "/v1/jobs/{id}", methods: []string{"GET"}, json: true, required: []string{"id"}},
	"jofogas_ad":                    {path: "/v2/jofogas/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"jofogas_search":                {path: "/v2/jofogas/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"joybuy_product":                {path: "/v2/joybuy/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"joybuy_search":                 {path: "/v2/joybuy/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kffhealthnews_article":         {path: "/v2/kffhealthnews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kffhealthnews_search":          {path: "/v2/kffhealthnews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"kick_user_info":                {path: "/v2/kick/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kijiji_ad":                     {path: "/v2/kijiji/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kijiji_search":                 {path: "/v2/kijiji/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kleinanzeigen_ad":              {path: "/v2/kleinanzeigen/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kleinanzeigen_search":          {path: "/v2/kleinanzeigen/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"komplett_product":              {path: "/v2/komplett/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"komplett_search":               {path: "/v2/komplett/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"koreaherald_article":           {path: "/v2/koreaherald/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"koreaherald_search":            {path: "/v2/koreaherald/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"kotaku_article":                {path: "/v2/kotaku/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kotaku_search":                 {path: "/v2/kotaku/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"krebs_article":                 {path: "/v2/krebs/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"krebs_search":                  {path: "/v2/krebs/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"kroger_product":                {path: "/v2/kroger/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"kroger_search":                 {path: "/v2/kroger/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lacroix_article":               {path: "/v2/lacroix/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lacroix_search":                {path: "/v2/lacroix/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lamudi_ad":                     {path: "/v2/lamudi/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lamudi_search":                 {path: "/v2/lamudi/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"latimes_article":               {path: "/v2/latimes/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"latimes_search":                {path: "/v2/latimes/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"launchingnext_search":          {path: "/v2/launchingnext/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"launchingnext_startup":         {path: "/v2/launchingnext/startup", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leboncoin_ad":                  {path: "/v2/leboncoin/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leboncoin_search":              {path: "/v2/leboncoin/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leboncoin_search_api":          {path: "/v2/leboncoin/search_api", methods: []string{"POST"}, json: true, required: []string{}},
	"lefigaro_article":              {path: "/v2/lefigaro/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lefigaro_search":               {path: "/v2/lefigaro/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lego_product":                  {path: "/v2/lego/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lego_search":                   {path: "/v2/lego/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lemonde_article":               {path: "/v2/lemonde/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lemonde_search":                {path: "/v2/lemonde/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lenovo_product":                {path: "/v2/lenovo/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lenovo_search":                 {path: "/v2/lenovo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leparisien_article":            {path: "/v2/leparisien/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leparisien_search":             {path: "/v2/leparisien/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lequipe_article":               {path: "/v2/lequipe/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lequipe_search":                {path: "/v2/lequipe/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"leroymerlin_product":           {path: "/v2/leroymerlin/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"leroymerlin_search":            {path: "/v2/leroymerlin/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lesechos_article":              {path: "/v2/lesechos/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lesechos_search":               {path: "/v2/lesechos/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lexpress_article":              {path: "/v2/lexpress/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lexpress_search":               {path: "/v2/lexpress/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lidl_product":                  {path: "/v2/lidl/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lidl_search":                   {path: "/v2/lidl/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedin_company_info":         {path: "/v2/linkedin/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"linkedin_job_count":            {path: "/v2/linkedin/job/count", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"linkedin_job_info":             {path: "/v2/linkedin/job/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedin_job_search":           {path: "/v2/linkedin/job/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"linkedin_job_suggest":          {path: "/v2/linkedin/job/suggest", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedin_post_info":            {path: "/v2/linkedin/post/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedin_product_info":         {path: "/v2/linkedin/product/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedin_profile_info":         {path: "/v2/linkedin/profile/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedinadlibrary_ad":          {path: "/v2/linkedinadlibrary/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"linkedinadlibrary_search":      {path: "/v2/linkedinadlibrary/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"lobs_article":                  {path: "/v2/lobs/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"lobs_search":                   {path: "/v2/lobs/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"loopnet_property":              {path: "/v2/loopnet/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"loopnet_search":                {path: "/v2/loopnet/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"macys_product":                 {path: "/v2/macys/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"macys_search":                  {path: "/v2/macys/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"maersk_tracking":               {path: "/v2/maersk/tracking", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mango_product":                 {path: "/v2/mango/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mango_search":                  {path: "/v2/mango/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"manomano_product":              {path: "/v2/manomano/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"manomano_product_offer":        {path: "/v2/manomano/product/offer", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"manomano_search":               {path: "/v2/manomano/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"marianne_article":              {path: "/v2/marianne/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"marianne_search":               {path: "/v2/marianne/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"marketingdive_article":         {path: "/v2/marketingdive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"marketingdive_search":          {path: "/v2/marketingdive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"marktplaats_ad":                {path: "/v2/marktplaats/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"marktplaats_search":            {path: "/v2/marktplaats/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mascus_ad":                     {path: "/v2/mascus/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mascus_search":                 {path: "/v2/mascus/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mediamarkt_product":            {path: "/v2/mediamarkt/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mediamarkt_search":             {path: "/v2/mediamarkt/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mekonomen_product":             {path: "/v2/mekonomen/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mekonomen_search":              {path: "/v2/mekonomen/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mercari_item":                  {path: "/v2/mercari/item", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mercari_search":                {path: "/v2/mercari/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"microlaunch_product":           {path: "/v2/microlaunch/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"microlaunch_search":            {path: "/v2/microlaunch/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"micromania_product":            {path: "/v2/micromania/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"micromania_search":             {path: "/v2/micromania/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"milanuncios_search":            {path: "/v2/milanuncios/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mobile_ad":                     {path: "/v2/mobile/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mobile_search":                 {path: "/v2/mobile/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mongabay_article":              {path: "/v2/mongabay/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"mongabay_search":               {path: "/v2/mongabay/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"morele_product":                {path: "/v2/morele/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"morele_search":                 {path: "/v2/morele/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"motherjones_article":           {path: "/v2/motherjones/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"motherjones_search":            {path: "/v2/motherjones/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"motor1_article":                {path: "/v2/motor1/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"motor1_search":                 {path: "/v2/motor1/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"mrbricolage_suggest":           {path: "/v2/mrbricolage/suggest", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"msc_search":                    {path: "/v2/msc/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"myntra_product":                {path: "/v2/myntra/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"myntra_search":                 {path: "/v2/myntra/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nationalmortgagenews_article":  {path: "/v2/nationalmortgagenews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nationalmortgagenews_search":   {path: "/v2/nationalmortgagenews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"nbcnews_article":               {path: "/v2/nbcnews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nbcnews_search":                {path: "/v2/nbcnews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"newegg_product":                {path: "/v2/newegg/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"newegg_search":                 {path: "/v2/newegg/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"news24_article":                {path: "/v2/news24/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"news24_search":                 {path: "/v2/news24/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"newsweek_article":              {path: "/v2/newsweek/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"newsweek_search":               {path: "/v2/newsweek/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"nike_product":                  {path: "/v2/nike/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"northdata_company":             {path: "/v2/northdata/company", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"northdata_search":              {path: "/v2/northdata/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nos_article":                   {path: "/v2/nos/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nos_search":                    {path: "/v2/nos/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"novethic_article":              {path: "/v2/novethic/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"novethic_search":               {path: "/v2/novethic/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"npi_provider":                  {path: "/v2/npi/provider", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"npi_search":                    {path: "/v2/npi/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"npr_article":                   {path: "/v2/npr/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"npr_search":                    {path: "/v2/npr/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"nypost_article":                {path: "/v2/nypost/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"nypost_search":                 {path: "/v2/nypost/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"oceanio_search":                {path: "/v2/oceanio/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"offerup_search":                {path: "/v2/offerup/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"olx_ad":                        {path: "/v2/olx/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"olx_search":                    {path: "/v2/olx/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"openhunts_product":             {path: "/v2/openhunts/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"openhunts_search":              {path: "/v2/openhunts/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"opisto_product":                {path: "/v2/opisto/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"opisto_search":                 {path: "/v2/opisto/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"oscaro_product":                {path: "/v2/oscaro/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"oscaro_search":                 {path: "/v2/oscaro/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ouestfrance_article":           {path: "/v2/ouestfrance/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ouestfrance_search":            {path: "/v2/ouestfrance/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"ovoko_ad":                      {path: "/v2/ovoko/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ovoko_search":                  {path: "/v2/ovoko/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"owler_company_info":            {path: "/v2/owler/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"owler_search":                  {path: "/v2/owler/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pagesjaunes_page_info":         {path: "/v2/pagesjaunes/page/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pagesjaunes_search":            {path: "/v2/pagesjaunes/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"patreon_profile_info":          {path: "/v2/patreon/profile/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"patreon_search":                {path: "/v2/patreon/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pcgamer_article":               {path: "/v2/pcgamer/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pcgamer_search":                {path: "/v2/pcgamer/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"peerlist_launch":               {path: "/v2/peerlist/launch", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"peerlist_search":               {path: "/v2/peerlist/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"petsmart_product":              {path: "/v2/petsmart/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"petsmart_search":               {path: "/v2/petsmart/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"picard_product":                {path: "/v2/picard/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"picard_search":                 {path: "/v2/picard/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pinterest_user_info":           {path: "/v2/pinterest/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pitchbook_company_info":        {path: "/v2/pitchbook/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pitchbook_search":              {path: "/v2/pitchbook/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pointp_product":                {path: "/v2/pointp/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"pointp_search":                 {path: "/v2/pointp/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"polygon_article":               {path: "/v2/polygon/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"polygon_search":                {path: "/v2/polygon/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"poshmark_product":              {path: "/v2/poshmark/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"poshmark_search":               {path: "/v2/poshmark/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"prnewswire_article":            {path: "/v2/prnewswire/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"prnewswire_search":             {path: "/v2/prnewswire/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"producthunt_product_info":      {path: "/v2/producthunt/product/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"propublica_article":            {path: "/v2/propublica/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"propublica_search":             {path: "/v2/propublica/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"proshop_product":               {path: "/v2/proshop/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"proshop_search":                {path: "/v2/proshop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"puma_product":                  {path: "/v2/puma/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"puma_search":                   {path: "/v2/puma/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"quoka_ad":                      {path: "/v2/quoka/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"quoka_search":                  {path: "/v2/quoka/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rappi_product":                 {path: "/v2/rappi/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rappi_search":                  {path: "/v2/rappi/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ratemyprofessors_professor":    {path: "/v2/ratemyprofessors/professor", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ratemyprofessors_search":       {path: "/v2/ratemyprofessors/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"realestatecomau_search":        {path: "/v2/realestatecomau/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"realtor_property":              {path: "/v2/realtor/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"realtor_search":                {path: "/v2/realtor/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"redfin_property":               {path: "/v2/redfin/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"redfin_search":                 {path: "/v2/redfin/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reichelt_product":              {path: "/v2/reichelt/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reichelt_search":               {path: "/v2/reichelt/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reporterre_article":            {path: "/v2/reporterre/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reporterre_search":             {path: "/v2/reporterre/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"repubblica_article":            {path: "/v2/repubblica/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"repubblica_search":             {path: "/v2/repubblica/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"responsiblestatecraft_article": {path: "/v2/responsiblestatecraft/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"responsiblestatecraft_search":  {path: "/v2/responsiblestatecraft/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"restaurantdive_article":        {path: "/v2/restaurantdive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"restaurantdive_search":         {path: "/v2/restaurantdive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"retaildive_article":            {path: "/v2/retaildive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"retaildive_search":             {path: "/v2/retaildive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"reuters_article":               {path: "/v2/reuters/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reuters_search":                {path: "/v2/reuters/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reverb_product":                {path: "/v2/reverb/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"reverb_search":                 {path: "/v2/reverb/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rexel_product":                 {path: "/v2/rexel/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rexel_search":                  {path: "/v2/rexel/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rfi_article":                   {path: "/v2/rfi/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rfi_search":                    {path: "/v2/rfi/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"rightmove_property":            {path: "/v2/rightmove/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rightmove_search":              {path: "/v2/rightmove/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rockpapershotgun_article":      {path: "/v2/rockpapershotgun/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rockpapershotgun_search":       {path: "/v2/rockpapershotgun/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"royalcaribbean_search":         {path: "/v2/royalcaribbean/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"rsonline_product":              {path: "/v2/rsonline/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rsonline_search":               {path: "/v2/rsonline/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rtbf_article":                  {path: "/v2/rtbf/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rtbf_search":                   {path: "/v2/rtbf/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"rts_article":                   {path: "/v2/rts/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rts_search":                    {path: "/v2/rts/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"rusi_article":                  {path: "/v2/rusi/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"rusi_search":                   {path: "/v2/rusi/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"saashub_alternatives":          {path: "/v2/saashub/alternatives", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"saashub_product":               {path: "/v2/saashub/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"saashub_search":                {path: "/v2/saashub/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"scmp_article":                  {path: "/v2/scmp/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"scmp_search":                   {path: "/v2/scmp/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"scotusblog_article":            {path: "/v2/scotusblog/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"scotusblog_search":             {path: "/v2/scotusblog/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"securityweek_article":          {path: "/v2/securityweek/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"securityweek_search":           {path: "/v2/securityweek/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"seek_job":                      {path: "/v2/seek/job", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seek_search":                   {path: "/v2/seek/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seekingalpha_article":          {path: "/v2/seekingalpha/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seekingalpha_search":           {path: "/v2/seekingalpha/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"seloger_agency":                {path: "/v2/seloger/agency", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seloger_agency_rent":           {path: "/v2/seloger/agency/rent", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seloger_agency_sale":           {path: "/v2/seloger/agency/sale", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seloger_property":              {path: "/v2/seloger/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"seloger_search":                {path: "/v2/seloger/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"sephora_product":               {path: "/v2/sephora/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"sephora_search":                {path: "/v2/sephora/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shein_product":                 {path: "/v2/shein/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shein_search":                  {path: "/v2/shein/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shophouzz_product":             {path: "/v2/shophouzz/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shopify_apps":                  {path: "/v2/shopify/apps", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shopify_catalog":               {path: "/v2/shopify/catalog", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shopify_collections":           {path: "/v2/shopify/collections", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"shopify_product":               {path: "/v2/shopify/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"si_article":                    {path: "/v2/si/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"si_search":                     {path: "/v2/si/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"similarweb_domain":             {path: "/v2/similarweb/domain", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"similarweb_search":             {path: "/v2/similarweb/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"skruvat_product":               {path: "/v2/skruvat/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"skruvat_search":                {path: "/v2/skruvat/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"slate_article":                 {path: "/v2/slate/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"slate_search":                  {path: "/v2/slate/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"smh_article":                   {path: "/v2/smh/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"smh_search":                    {path: "/v2/smh/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"snapeda_product":               {path: "/v2/snapeda/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"snapeda_search":                {path: "/v2/snapeda/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"spiegel_article":               {path: "/v2/spiegel/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"spiegel_search":                {path: "/v2/spiegel/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"stadiumgoods_product":          {path: "/v2/stadiumgoods/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"starbucks_menu":                {path: "/v2/starbucks/menu", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"starbucks_product":             {path: "/v2/starbucks/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"starbucks_search":              {path: "/v2/starbucks/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"statnews_article":              {path: "/v2/statnews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"statnews_search":               {path: "/v2/statnews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"stats":                         {path: "/v2/stats", methods: []string{"GET"}, json: true, required: []string{}},
	"steam_product":                 {path: "/v2/steam/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"steam_search":                  {path: "/v2/steam/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"stockx_product":                {path: "/v2/stockx/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"stockx_search":                 {path: "/v2/stockx/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"stockx_trends":                 {path: "/v2/stockx/trends", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"straitstimes_article":          {path: "/v2/straitstimes/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"straitstimes_search":           {path: "/v2/straitstimes/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"stubhub_event":                 {path: "/v2/stubhub/event", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"stubhub_search":                {path: "/v2/stubhub/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"subito_ad":                     {path: "/v2/subito/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"subito_search":                 {path: "/v2/subito/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"supplychaindive_article":       {path: "/v2/supplychaindive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"supplychaindive_search":        {path: "/v2/supplychaindive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"taaft_search":                  {path: "/v2/taaft/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"taaft_tool":                    {path: "/v2/taaft/tool", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"target_product":                {path: "/v2/target/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"target_search":                 {path: "/v2/target/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tdlr_license":                  {path: "/v2/tdlr/license", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tdlr_search":                   {path: "/v2/tdlr/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"techcrunch_article":            {path: "/v2/techcrunch/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"techcrunch_search":             {path: "/v2/techcrunch/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"ted_notice":                    {path: "/v2/ted/notice", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ted_search":                    {path: "/v2/ted/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thalia_product":                {path: "/v2/thalia/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thalia_search":                 {path: "/v2/thalia/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thansen_product":               {path: "/v2/thansen/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thansen_search":                {path: "/v2/thansen/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theconversation_article":       {path: "/v2/theconversation/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theconversation_search":        {path: "/v2/theconversation/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thediplomat_article":           {path: "/v2/thediplomat/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thediplomat_search":            {path: "/v2/thediplomat/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thefork_restaurant":            {path: "/v2/thefork/restaurant", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thefork_search":                {path: "/v2/thefork/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theguardian_article":           {path: "/v2/theguardian/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theguardian_search":            {path: "/v2/theguardian/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thehackernews_article":         {path: "/v2/thehackernews/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thehackernews_search":          {path: "/v2/thehackernews/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thehill_article":               {path: "/v2/thehill/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thehill_search":                {path: "/v2/thehill/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thehindu_article":              {path: "/v2/thehindu/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thehindu_search":               {path: "/v2/thehindu/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"theintercept_article":          {path: "/v2/theintercept/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theintercept_search":           {path: "/v2/theintercept/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"therealdeal_article":           {path: "/v2/therealdeal/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"therealdeal_search":            {path: "/v2/therealdeal/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"therecord_article":             {path: "/v2/therecord/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"therecord_search":              {path: "/v2/therecord/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"theverge_article":              {path: "/v2/theverge/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"theverge_search":               {path: "/v2/theverge/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"thomasnet_company":             {path: "/v2/thomasnet/company", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"thomasnet_search":              {path: "/v2/thomasnet/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ticketmaster_event":            {path: "/v2/ticketmaster/event", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"ticketmaster_search":           {path: "/v2/ticketmaster/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tiktok_post_info":              {path: "/v2/tiktok/post/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tiktok_user_info":              {path: "/v2/tiktok/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tiktoktopads_ad":               {path: "/v2/tiktoktopads/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tiktoktopads_search":           {path: "/v2/tiktoktopads/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"time_article":                  {path: "/v2/time/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"time_search":                   {path: "/v2/time/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"timesofindia_article":          {path: "/v2/timesofindia/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"timesofindia_search":           {path: "/v2/timesofindia/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"tinylaunch_product":            {path: "/v2/tinylaunch/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tinylaunch_search":             {path: "/v2/tinylaunch/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tori_ad":                       {path: "/v2/tori/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tori_search":                   {path: "/v2/tori/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tradeaplane_listing":           {path: "/v2/tradeaplane/listing", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tradeaplane_search":            {path: "/v2/tradeaplane/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tradera_ad":                    {path: "/v2/tradera/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tradera_search":                {path: "/v2/tradera/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"trustpilot_company_info":       {path: "/v2/trustpilot/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tutti_ad":                      {path: "/v2/tutti/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tutti_search":                  {path: "/v2/tutti/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tweedehands_ad":                {path: "/v2/tweedehands/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"tweedehands_search":            {path: "/v2/tweedehands/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"uneed_alternatives":            {path: "/v2/uneed/alternatives", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"uneed_product":                 {path: "/v2/uneed/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"uneed_search":                  {path: "/v2/uneed/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"uniqlo_product":                {path: "/v2/uniqlo/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"untappd_beer":                  {path: "/v2/untappd/beer", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"untappd_search":                {path: "/v2/untappd/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"upwork_freelancer":             {path: "/v2/upwork/freelancer", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"upwork_jobs":                   {path: "/v2/upwork/jobs", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"upwork_services":               {path: "/v2/upwork/services", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"upwork_services_info":          {path: "/v2/upwork/services/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"usage":                         {path: "/v2/usage", methods: []string{"GET"}, json: true, required: []string{}},
	"usaspending_award":             {path: "/v2/usaspending/award", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"usaspending_search":            {path: "/v2/usaspending/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"usatoday_article":              {path: "/v2/usatoday/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"usatoday_search":               {path: "/v2/usatoday/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"utilitydive_article":           {path: "/v2/utilitydive/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"utilitydive_search":            {path: "/v2/utilitydive/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"v_20minutes_article":           {path: "/v2/20minutes/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"v_20minutes_search":            {path: "/v2/20minutes/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"variety_article":               {path: "/v2/variety/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"variety_search":                {path: "/v2/variety/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"verkkokauppa_product":          {path: "/v2/verkkokauppa/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"verkkokauppa_search":           {path: "/v2/verkkokauppa/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vestiairecollective_product":   {path: "/v2/vestiairecollective/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vestiairecollective_search":    {path: "/v2/vestiairecollective/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vg247_article":                 {path: "/v2/vg247/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vg247_search":                  {path: "/v2/vg247/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"vikingcruises_search":          {path: "/v2/vikingcruises/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vinted_item":                   {path: "/v2/vinted/item", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vinted_search":                 {path: "/v2/vinted/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vinted_user_info":              {path: "/v2/vinted/user/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"virginvoyages_sailing":         {path: "/v2/virginvoyages/sailing", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"virginvoyages_search":          {path: "/v2/virginvoyages/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"vivanuncios_ad":                {path: "/v2/vivanuncios/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vivanuncios_search":            {path: "/v2/vivanuncios/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vivareal_property":             {path: "/v2/vivareal/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vivareal_search":               {path: "/v2/vivareal/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vox_article":                   {path: "/v2/vox/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"vox_search":                    {path: "/v2/vox/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"wallapop_ad":                   {path: "/v2/wallapop/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"wallapop_search":               {path: "/v2/wallapop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"walmart_product":               {path: "/v2/walmart/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"walmart_reviews":               {path: "/v2/walmart/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"walmart_search":                {path: "/v2/walmart/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"walmart_seller":                {path: "/v2/walmart/seller", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"walmart_suggest":               {path: "/v2/walmart/suggest", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"warontherocks_article":         {path: "/v2/warontherocks/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"warontherocks_search":          {path: "/v2/warontherocks/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"washingtonpost_article":        {path: "/v2/washingtonpost/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"washingtonpost_search":         {path: "/v2/washingtonpost/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"website_antibot":               {path: "/v2/website/antibot", methods: []string{"GET"}, json: true, required: []string{"query"}},
	"website_crawler":               {path: "/v2/website/crawler", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"website_email_phone_extractor": {path: "/v2/website/email_phone_extractor", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"website_rendering":             {path: "/v2/website/rendering", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"website_screenshot":            {path: "/v2/website/screenshot", methods: []string{"GET", "POST"}, json: false, required: []string{"url"}},
	"website_technology":            {path: "/v2/website/technology", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"website_webunlocker":           {path: "/v2/website/webunlocker", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"weibo_post_info":               {path: "/v2/weibo/post/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"weibo_search":                  {path: "/v2/weibo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"welcometothejungle_company":    {path: "/v2/welcometothejungle/company", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"welcometothejungle_search":     {path: "/v2/welcometothejungle/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"wellfound_company_info":        {path: "/v2/wellfound/company/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"whatnot_product":               {path: "/v2/whatnot/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"whatnot_search":                {path: "/v2/whatnot/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"willhaben_ad":                  {path: "/v2/willhaben/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"willhaben_search":              {path: "/v2/willhaben/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"worten_product":                {path: "/v2/worten/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"worten_search":                 {path: "/v2/worten/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"x_post_info":                   {path: "/v2/x/post/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"x_profile_info":                {path: "/v2/x/profile/info", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yahoo_search":                  {path: "/v2/yahoo/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yahoofinance_article":          {path: "/v2/yahoofinance/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yahoofinance_search":           {path: "/v2/yahoofinance/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"yahoosports_article":           {path: "/v2/yahoosports/article", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yahoosports_search":            {path: "/v2/yahoosports/search", methods: []string{"GET", "POST"}, json: true, required: []string{}},
	"yellowpages_business":          {path: "/v2/yellowpages/business", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yellowpages_search":            {path: "/v2/yellowpages/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yelp_business":                 {path: "/v2/yelp/business", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yelp_reviews":                  {path: "/v2/yelp/reviews", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"yelp_search":                   {path: "/v2/yelp/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zalando_product":               {path: "/v2/zalando/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zalando_search":                {path: "/v2/zalando/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zapimoveis_ad":                 {path: "/v2/zapimoveis/ad", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zapimoveis_search":             {path: "/v2/zapimoveis/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zazzle_product":                {path: "/v2/zazzle/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zazzle_search":                 {path: "/v2/zazzle/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zillow_property":               {path: "/v2/zillow/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zillow_search":                 {path: "/v2/zillow/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zonaprop_property":             {path: "/v2/zonaprop/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zonaprop_search":               {path: "/v2/zonaprop/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zoopla_property":               {path: "/v2/zoopla/property", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zoopla_search":                 {path: "/v2/zoopla/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zooplus_product":               {path: "/v2/zooplus/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zooplus_search":                {path: "/v2/zooplus/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zoro_product":                  {path: "/v2/zoro/product", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
	"zoro_search":                   {path: "/v2/zoro/search", methods: []string{"GET", "POST"}, json: true, required: []string{"query"}},
}
