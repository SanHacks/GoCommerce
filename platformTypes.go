package main

type jokes struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Setup  string `json:"setup"`
	Punchl string `json:"punchline"`
}

type RonSwan struct {
	Quote string `json:"quote"`
}

type GenerateImages struct {
	Created int `json:"created"`
	Data    []struct {
		Url string `json:"url"`
	} `json:"data"`
}

type GithubUser struct {
	Login             string `json:"login"`
	Id                int    `json:"id"`
	NodeId            string `json:"node_id"`
	AvatarUrl         string `json:"avatar_url"`
	GravatarId        string `json:"gravatar_id"`
	Url               string `json:"url"`
	HtmlUrl           string `json:"html_url"`
	FollowersUrl      string `json:"followers_url"`
	FollowingUrl      string `json:"following_url"`
	GistsUrl          string `json:"gists_url"`
	StarredUrl        string `json:"starred_url"`
	SubscriptionsUrl  string `json:"subscriptions_url"`
	OrganizationsUrl  string `json:"organizations_url"`
	ReposUrl          string `json:"repos_url"`
	EventsUrl         string `json:"events_url"`
	ReceivedEventsUrl string `json:"received_events_url"`
	Type              string `json:"type"`
	SiteAdmin         bool   `json:"site_admin"`
	Name              string `json:"name"`
	Company           string `json:"company"`
	Blog              string `json:"blog"`
	Location          string `json:"location"`
	Email             string `json:"email"`
	Hireable          bool   `json:"hireable"`
	Bio               string `json:"bio"`
	PublicRepos       int    `json:"public_repos"`
	PublicGists       int    `json:"public_gists"`
	Followers         int    `json:"followers"`
	Following         int    `json:"following"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type ecwidProduct struct {
	Id             int    `json:"id"`
	Sku            string `json:"sku"`
	ThumbnailUrl   string `json:"thumbnailUrl"`
	Unlimited      bool   `json:"unlimited"`
	InStock        bool   `json:"inStock"`
	Name           string `json:"name"`
	NameTranslated struct {
		En string `json:"en"`
	} `json:"nameTranslated"`
	Price                          float64 `json:"price"`
	PriceInProductList             float64 `json:"priceInProductList"`
	DefaultDisplayedPrice          float64 `json:"defaultDisplayedPrice"`
	DefaultDisplayedPriceFormatted string  `json:"defaultDisplayedPriceFormatted"`
	CostPrice                      int     `json:"costPrice"`
	Tax                            struct {
		Taxable                        bool          `json:"taxable"`
		DefaultLocationIncludedTaxRate int           `json:"defaultLocationIncludedTaxRate"`
		EnabledManualTaxes             []interface{} `json:"enabledManualTaxes"`
		TaxClassCode                   string        `json:"taxClassCode"`
	} `json:"tax"`
	IsShippingRequired bool   `json:"isShippingRequired"`
	Weight             int    `json:"weight"`
	Url                string `json:"url"`
	Created            string `json:"created"`
	Updated            string `json:"updated"`
	CreateTimestamp    int    `json:"createTimestamp"`
	UpdateTimestamp    int    `json:"updateTimestamp"`
	ProductClassId     int    `json:"productClassId"`
	Enabled            bool   `json:"enabled"`
	Options            []struct {
		Type           string `json:"type"`
		Name           string `json:"name"`
		NameTranslated struct {
			En string `json:"en"`
		} `json:"nameTranslated"`
		Choices []struct {
			Text           string `json:"text"`
			TextTranslated struct {
				En string `json:"en"`
			} `json:"textTranslated"`
			PriceModifier     int    `json:"priceModifier"`
			PriceModifierType string `json:"priceModifierType"`
		} `json:"choices"`
		DefaultChoice int  `json:"defaultChoice"`
		Required      bool `json:"required"`
	} `json:"options"`
	WarningLimit          int  `json:"warningLimit"`
	FixedShippingRateOnly bool `json:"fixedShippingRateOnly"`
	FixedShippingRate     int  `json:"fixedShippingRate"`
	Shipping              struct {
		Type            string        `json:"type"`
		MethodMarkup    int           `json:"methodMarkup"`
		FlatRate        int           `json:"flatRate"`
		DisabledMethods []interface{} `json:"disabledMethods"`
		EnabledMethods  []interface{} `json:"enabledMethods"`
	} `json:"shipping"`
	DefaultCombinationId int    `json:"defaultCombinationId"`
	ImageUrl             string `json:"imageUrl"`
	SmallThumbnailUrl    string `json:"smallThumbnailUrl"`
	HdThumbnailUrl       string `json:"hdThumbnailUrl"`
	OriginalImageUrl     string `json:"originalImageUrl"`
	OriginalImage        struct {
		Url    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"originalImage"`
	BorderInfo struct {
		DominatingColor struct {
			Red   int `json:"red"`
			Green int `json:"green"`
			Blue  int `json:"blue"`
			Alpha int `json:"alpha"`
		} `json:"dominatingColor"`
		Homogeneity bool `json:"homogeneity"`
	} `json:"borderInfo"`
	Description           string `json:"description"`
	DescriptionTranslated struct {
		En string `json:"en"`
	} `json:"descriptionTranslated"`
	GalleryImages []struct {
		Id                int    `json:"id"`
		Url               string `json:"url"`
		Thumbnail         string `json:"thumbnail"`
		OriginalImageUrl  string `json:"originalImageUrl"`
		ImageUrl          string `json:"imageUrl"`
		HdThumbnailUrl    string `json:"hdThumbnailUrl"`
		ThumbnailUrl      string `json:"thumbnailUrl"`
		SmallThumbnailUrl string `json:"smallThumbnailUrl"`
		Width             int    `json:"width"`
		Height            int    `json:"height"`
		OrderBy           int    `json:"orderBy"`
		BorderInfo        struct {
			DominatingColor struct {
				Red   int `json:"red"`
				Green int `json:"green"`
				Blue  int `json:"blue"`
				Alpha int `json:"alpha"`
			} `json:"dominatingColor"`
			Homogeneity bool `json:"homogeneity"`
		} `json:"borderInfo"`
	} `json:"galleryImages"`
	Media struct {
		Images []struct {
			Id               string `json:"id"`
			IsMain           bool   `json:"isMain"`
			OrderBy          int    `json:"orderBy"`
			Image160PxUrl    string `json:"image160pxUrl"`
			Image400PxUrl    string `json:"image400pxUrl"`
			Image800PxUrl    string `json:"image800pxUrl"`
			Image1500PxUrl   string `json:"image1500pxUrl"`
			ImageOriginalUrl string `json:"imageOriginalUrl"`
		} `json:"images"`
	} `json:"media"`
	CategoryIds        []interface{} `json:"categoryIds"`
	Categories         []interface{} `json:"categories"`
	DefaultCategoryId  int           `json:"defaultCategoryId"`
	SeoTitle           string        `json:"seoTitle"`
	SeoTitleTranslated struct {
		En string `json:"en"`
	} `json:"seoTitleTranslated"`
	SeoDescription           string `json:"seoDescription"`
	SeoDescriptionTranslated struct {
		En string `json:"en"`
	} `json:"seoDescriptionTranslated"`
	Attributes      []interface{} `json:"attributes"`
	Files           []interface{} `json:"files"`
	RelatedProducts struct {
		ProductIds      []interface{} `json:"productIds"`
		RelatedCategory struct {
			Enabled      bool `json:"enabled"`
			CategoryId   int  `json:"categoryId"`
			ProductCount int  `json:"productCount"`
		} `json:"relatedCategory"`
	} `json:"relatedProducts"`
	Combinations            []interface{} `json:"combinations"`
	ShippingPreparationTime struct {
	} `json:"shippingPreparationTime"`
	ShowDeliveryTimeInStorefront  bool   `json:"showDeliveryTimeInStorefront"`
	Volume                        int    `json:"volume"`
	ShowOnFrontpage               int    `json:"showOnFrontpage"`
	IsSampleProduct               bool   `json:"isSampleProduct"`
	GoogleItemCondition           string `json:"googleItemCondition"`
	IsGiftCard                    bool   `json:"isGiftCard"`
	DiscountsAllowed              bool   `json:"discountsAllowed"`
	NameYourPriceEnabled          bool   `json:"nameYourPriceEnabled"`
	ProductCondition              string `json:"productCondition"`
	OutOfStockVisibilityBehaviour string `json:"outOfStockVisibilityBehaviour"`
}

type ecwidProducts struct {
	Total  int `json:"total"`
	Count  int `json:"count"`
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	Items  []struct {
		Id             int    `json:"id"`
		Sku            string `json:"sku"`
		ThumbnailUrl   string `json:"thumbnailUrl"`
		Quantity       int    `json:"quantity"`
		Unlimited      bool   `json:"unlimited"`
		InStock        bool   `json:"inStock"`
		Name           string `json:"name"`
		NameTranslated struct {
			En string `json:"en"`
		} `json:"nameTranslated"`
		Price                          float64 `json:"price"`
		PriceInProductList             float64 `json:"priceInProductList"`
		DefaultDisplayedPrice          float64 `json:"defaultDisplayedPrice"`
		DefaultDisplayedPriceFormatted string  `json:"defaultDisplayedPriceFormatted"`
		CostPrice                      int     `json:"costPrice"`
		Tax                            struct {
			Taxable                        bool          `json:"taxable"`
			DefaultLocationIncludedTaxRate int           `json:"defaultLocationIncludedTaxRate"`
			EnabledManualTaxes             []interface{} `json:"enabledManualTaxes"`
			TaxClassCode                   string        `json:"taxClassCode"`
		} `json:"tax"`
		IsShippingRequired bool   `json:"isShippingRequired"`
		Weight             int    `json:"weight"`
		Url                string `json:"url"`
		Created            string `json:"created"`
		Updated            string `json:"updated"`
		CreateTimestamp    int    `json:"createTimestamp"`
		UpdateTimestamp    int    `json:"updateTimestamp"`
		ProductClassId     int    `json:"productClassId"`
		Enabled            bool   `json:"enabled"`
		Options            []struct {
			Type           string `json:"type"`
			Name           string `json:"name"`
			NameTranslated struct {
				En string `json:"en"`
			} `json:"nameTranslated"`
			Choices []struct {
				Text           string `json:"text"`
				TextTranslated struct {
					En string `json:"en"`
				} `json:"textTranslated"`
				PriceModifier     int    `json:"priceModifier"`
				PriceModifierType string `json:"priceModifierType"`
			} `json:"choices"`
			DefaultChoice int  `json:"defaultChoice"`
			Required      bool `json:"required"`
		} `json:"options"`
		WarningLimit          int  `json:"warningLimit"`
		FixedShippingRateOnly bool `json:"fixedShippingRateOnly"`
		FixedShippingRate     int  `json:"fixedShippingRate"`
		Shipping              struct {
			Type            string        `json:"type"`
			MethodMarkup    int           `json:"methodMarkup"`
			FlatRate        int           `json:"flatRate"`
			DisabledMethods []interface{} `json:"disabledMethods"`
			EnabledMethods  []interface{} `json:"enabledMethods"`
		} `json:"shipping"`
		DefaultCombinationId int    `json:"defaultCombinationId"`
		ImageUrl             string `json:"imageUrl"`
		SmallThumbnailUrl    string `json:"smallThumbnailUrl"`
		HdThumbnailUrl       string `json:"hdThumbnailUrl"`
		OriginalImageUrl     string `json:"originalImageUrl"`
		OriginalImage        struct {
			Url    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"originalImage"`
		BorderInfo struct {
			DominatingColor struct {
				Red   int `json:"red"`
				Green int `json:"green"`
				Blue  int `json:"blue"`
				Alpha int `json:"alpha"`
			} `json:"dominatingColor"`
			Homogeneity bool `json:"homogeneity"`
		} `json:"borderInfo"`
		Description           string `json:"description"`
		DescriptionTranslated struct {
			En string `json:"en"`
		} `json:"descriptionTranslated"`
		GalleryImages []struct {
			Id                int    `json:"id"`
			Url               string `json:"url"`
			Thumbnail         string `json:"thumbnail"`
			OriginalImageUrl  string `json:"originalImageUrl"`
			ImageUrl          string `json:"imageUrl"`
			HdThumbnailUrl    string `json:"hdThumbnailUrl"`
			ThumbnailUrl      string `json:"thumbnailUrl"`
			SmallThumbnailUrl string `json:"smallThumbnailUrl"`
			Width             int    `json:"width"`
			Height            int    `json:"height"`
			OrderBy           int    `json:"orderBy"`
			BorderInfo        struct {
				DominatingColor struct {
					Red   int `json:"red"`
					Green int `json:"green"`
					Blue  int `json:"blue"`
					Alpha int `json:"alpha"`
				} `json:"dominatingColor"`
				Homogeneity bool `json:"homogeneity"`
			} `json:"borderInfo"`
		} `json:"galleryImages"`
		Media struct {
			Images []struct {
				Id               string `json:"id"`
				IsMain           bool   `json:"isMain"`
				OrderBy          int    `json:"orderBy"`
				Image160PxUrl    string `json:"image160pxUrl"`
				Image400PxUrl    string `json:"image400pxUrl"`
				Image800PxUrl    string `json:"image800pxUrl"`
				Image1500PxUrl   string `json:"image1500pxUrl"`
				ImageOriginalUrl string `json:"imageOriginalUrl"`
			} `json:"images"`
		} `json:"media"`
		CategoryIds        []interface{} `json:"categoryIds"`
		Categories         []interface{} `json:"categories"`
		DefaultCategoryId  int           `json:"defaultCategoryId"`
		SeoTitle           string        `json:"seoTitle"`
		SeoTitleTranslated struct {
			En string `json:"en"`
		} `json:"seoTitleTranslated"`
		SeoDescription           string `json:"seoDescription"`
		SeoDescriptionTranslated struct {
			En string `json:"en"`
		} `json:"seoDescriptionTranslated"`
		Attributes      []interface{} `json:"attributes"`
		Files           []interface{} `json:"files"`
		RelatedProducts struct {
			ProductIds      []interface{} `json:"productIds"`
			RelatedCategory struct {
				Enabled      bool `json:"enabled"`
				CategoryId   int  `json:"categoryId"`
				ProductCount int  `json:"productCount"`
			} `json:"relatedCategory"`
		} `json:"relatedProducts"`
		Combinations []struct {
			Id                int `json:"id"`
			CombinationNumber int `json:"combinationNumber"`
			Options           []struct {
				Name           string `json:"name"`
				NameTranslated struct {
					En string `json:"en"`
				} `json:"nameTranslated"`
				Value           string `json:"value"`
				ValueTranslated struct {
					En string `json:"en"`
				} `json:"valueTranslated"`
			} `json:"options"`
			InStock                        bool          `json:"inStock"`
			Unlimited                      bool          `json:"unlimited"`
			WarningLimit                   int           `json:"warningLimit"`
			Attributes                     []interface{} `json:"attributes"`
			DefaultDisplayedPrice          float64       `json:"defaultDisplayedPrice"`
			DefaultDisplayedPriceFormatted string        `json:"defaultDisplayedPriceFormatted"`
			Dimensions                     struct {
				Length int `json:"length"`
				Width  int `json:"width"`
				Height int `json:"height"`
			} `json:"dimensions"`
			Volume                        int    `json:"volume"`
			OutOfStockVisibilityBehaviour string `json:"outOfStockVisibilityBehaviour"`
			Quantity                      int    `json:"quantity,omitempty"`
			Sku                           string `json:"sku,omitempty"`
		} `json:"combinations"`
		Dimensions struct {
			Length int `json:"length"`
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"dimensions"`
		ShippingPreparationTime struct {
		} `json:"shippingPreparationTime"`
		ShowDeliveryTimeInStorefront bool   `json:"showDeliveryTimeInStorefront"`
		Volume                       int    `json:"volume"`
		ShowOnFrontpage              int    `json:"showOnFrontpage"`
		IsSampleProduct              bool   `json:"isSampleProduct"`
		GoogleItemCondition          string `json:"googleItemCondition"`
		IsGiftCard                   bool   `json:"isGiftCard"`
		DiscountsAllowed             bool   `json:"discountsAllowed"`
		NameYourPriceEnabled         bool   `json:"nameYourPriceEnabled"`
		SubscriptionSettings         struct {
			SubscriptionAllowed     bool `json:"subscriptionAllowed"`
			OneTimePurchaseAllowed  bool `json:"oneTimePurchaseAllowed"`
			RecurringChargeSettings []struct {
				RecurringInterval      string `json:"recurringInterval"`
				RecurringIntervalCount int    `json:"recurringIntervalCount"`
			} `json:"recurringChargeSettings"`
		} `json:"subscriptionSettings"`
		ProductCondition              string `json:"productCondition"`
		OutOfStockVisibilityBehaviour string `json:"outOfStockVisibilityBehaviour"`
	} `json:"items"`
}

type magentoProducts struct {
	Items []struct {
		Id                  int    `json:"id"`
		Sku                 string `json:"sku"`
		Name                string `json:"name"`
		AttributeSetId      int    `json:"attribute_set_id"`
		Price               int    `json:"price,omitempty"`
		Status              int    `json:"status"`
		Visibility          int    `json:"visibility"`
		TypeId              string `json:"type_id"`
		CreatedAt           string `json:"created_at"`
		UpdatedAt           string `json:"updated_at"`
		ExtensionAttributes struct {
			WebsiteIds    []int `json:"website_ids"`
			CategoryLinks []struct {
				Position   int    `json:"position"`
				CategoryId string `json:"category_id"`
			} `json:"category_links"`
			BundleProductOptions []struct {
				OptionId     int    `json:"option_id"`
				Title        string `json:"title"`
				Required     bool   `json:"required"`
				Type         string `json:"type"`
				Position     int    `json:"position"`
				Sku          string `json:"sku"`
				ProductLinks []struct {
					Id                string      `json:"id"`
					Sku               string      `json:"sku"`
					OptionId          int         `json:"option_id"`
					Qty               int         `json:"qty"`
					Position          int         `json:"position"`
					IsDefault         bool        `json:"is_default"`
					Price             int         `json:"price"`
					PriceType         interface{} `json:"price_type"`
					CanChangeQuantity int         `json:"can_change_quantity"`
				} `json:"product_links"`
			} `json:"bundle_product_options,omitempty"`
			ConfigurableProductOptions []struct {
				Id          int    `json:"id"`
				AttributeId string `json:"attribute_id"`
				Label       string `json:"label"`
				Position    int    `json:"position"`
				Values      []struct {
					ValueIndex int `json:"value_index"`
				} `json:"values"`
				ProductId int `json:"product_id"`
			} `json:"configurable_product_options,omitempty"`
			ConfigurableProductLinks []int `json:"configurable_product_links,omitempty"`
		} `json:"extension_attributes"`
		ProductLinks []struct {
			Sku                 string `json:"sku"`
			LinkType            string `json:"link_type"`
			LinkedProductSku    string `json:"linked_product_sku"`
			LinkedProductType   string `json:"linked_product_type"`
			Position            int    `json:"position"`
			ExtensionAttributes struct {
				Qty int `json:"qty"`
			} `json:"extension_attributes,omitempty"`
		} `json:"product_links"`
		Options             []interface{} `json:"options"`
		MediaGalleryEntries []struct {
			Id        int      `json:"id"`
			MediaType string   `json:"media_type"`
			Label     string   `json:"label"`
			Position  int      `json:"position"`
			Disabled  bool     `json:"disabled"`
			Types     []string `json:"types"`
			File      string   `json:"file"`
		} `json:"media_gallery_entries"`
		TierPrices       []interface{} `json:"tier_prices"`
		CustomAttributes []struct {
			AttributeCode string      `json:"attribute_code"`
			Value         interface{} `json:"value"`
		} `json:"custom_attributes"`
		Weight int `json:"weight,omitempty"`
	} `json:"items"`
	SearchCriteria struct {
		FilterGroups []interface{} `json:"filter_groups"`
		PageSize     int           `json:"page_size"`
	} `json:"search_criteria"`
	TotalCount int `json:"total_count"`
}
