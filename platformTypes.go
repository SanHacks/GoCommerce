package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"
)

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
type wixInventory struct {
	InventoryItems []struct {
		Id            string `json:"id"`
		ExternalId    string `json:"externalId"`
		ProductId     string `json:"productId"`
		TrackQuantity bool   `json:"trackQuantity"`
		Variants      []struct {
			VariantId            string `json:"variantId"`
			InStock              bool   `json:"inStock"`
			AvailableForPreorder bool   `json:"availableForPreorder"`
		} `json:"variants"`
		LastUpdated  time.Time `json:"lastUpdated"`
		NumericId    string    `json:"numericId"`
		PreorderInfo struct {
			Enabled bool `json:"enabled"`
		} `json:"preorderInfo"`
	} `json:"inventoryItems"`
	Metadata struct {
		Items  int `json:"items"`
		Offset int `json:"offset"`
	} `json:"metadata"`
	TotalResults int `json:"totalResults"`
}
type wixProducts struct {
	Products []struct {
		Id          string  `json:"id"`
		Name        string  `json:"name"`
		Slug        string  `json:"slug"`
		Visible     bool    `json:"visible"`
		ProductType string  `json:"productType"`
		Description string  `json:"description"`
		Sku         string  `json:"sku"`
		Weight      float64 `json:"weight"`
		WeightRange struct {
			MinValue float64 `json:"minValue"`
			MaxValue float64 `json:"maxValue"`
		} `json:"weightRange"`
		Stock struct {
			TrackInventory  bool   `json:"trackInventory"`
			InStock         bool   `json:"inStock"`
			InventoryStatus string `json:"inventoryStatus"`
		} `json:"stock"`
		Price struct {
			Currency        string  `json:"currency"`
			Price           float64 `json:"price"`
			DiscountedPrice float64 `json:"discountedPrice"`
			Formatted       struct {
				Price           string `json:"price"`
				DiscountedPrice string `json:"discountedPrice"`
			} `json:"formatted"`
		} `json:"price"`
		PriceData struct {
			Currency        string  `json:"currency"`
			Price           float64 `json:"price"`
			DiscountedPrice float64 `json:"discountedPrice"`
			Formatted       struct {
				Price           string `json:"price"`
				DiscountedPrice string `json:"discountedPrice"`
			} `json:"formatted"`
		} `json:"priceData"`
		ConvertedPriceData struct {
			Currency        string  `json:"currency"`
			Price           float64 `json:"price"`
			DiscountedPrice float64 `json:"discountedPrice"`
			Formatted       struct {
				Price           string `json:"price"`
				DiscountedPrice string `json:"discountedPrice"`
			} `json:"formatted"`
		} `json:"convertedPriceData"`
		PriceRange struct {
			MinValue float64 `json:"minValue"`
			MaxValue float64 `json:"maxValue"`
		} `json:"priceRange"`
		CostRange struct {
			MinValue float64 `json:"minValue"`
			MaxValue float64 `json:"maxValue"`
		} `json:"costRange"`
		AdditionalInfoSections []struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"additionalInfoSections"`
		Ribbons []struct {
			Text string `json:"text"`
		} `json:"ribbons"`
		Media struct {
			MainMedia struct {
				Thumbnail struct {
					Url    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"thumbnail"`
				MediaType string `json:"mediaType"`
				Title     string `json:"title"`
				Image     struct {
					Url    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"image"`
				Id string `json:"id"`
			} `json:"mainMedia"`
			Items []struct {
				Thumbnail struct {
					Url    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"thumbnail"`
				MediaType string `json:"mediaType"`
				Title     string `json:"title"`
				Image     struct {
					Url    string `json:"url"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"image"`
				Id string `json:"id"`
			} `json:"items"`
		} `json:"media"`
		CustomTextFields []interface{} `json:"customTextFields"`
		ManageVariants   bool          `json:"manageVariants"`
		ProductOptions   []struct {
			OptionType string `json:"optionType"`
			Name       string `json:"name"`
			Choices    []struct {
				Value       string `json:"value"`
				Description string `json:"description"`
				Media       struct {
					MainMedia struct {
						Thumbnail struct {
							Url    string `json:"url"`
							Width  int    `json:"width"`
							Height int    `json:"height"`
						} `json:"thumbnail"`
						MediaType string `json:"mediaType"`
						Title     string `json:"title"`
						Image     struct {
							Url    string `json:"url"`
							Width  int    `json:"width"`
							Height int    `json:"height"`
						} `json:"image"`
						Id string `json:"id"`
					} `json:"mainMedia,omitempty"`
					Items []struct {
						Thumbnail struct {
							Url    string `json:"url"`
							Width  int    `json:"width"`
							Height int    `json:"height"`
						} `json:"thumbnail"`
						MediaType string `json:"mediaType"`
						Title     string `json:"title"`
						Image     struct {
							Url    string `json:"url"`
							Width  int    `json:"width"`
							Height int    `json:"height"`
						} `json:"image"`
						Id string `json:"id"`
					} `json:"items"`
				} `json:"media,omitempty"`
				InStock bool `json:"inStock"`
				Visible bool `json:"visible"`
			} `json:"choices"`
		} `json:"productOptions"`
		ProductPageUrl struct {
			Base string `json:"base"`
			Path string `json:"path"`
		} `json:"productPageUrl"`
		NumericId       string `json:"numericId"`
		InventoryItemId string `json:"inventoryItemId"`
		Discount        struct {
			Type  string  `json:"type"`
			Value float64 `json:"value"`
		} `json:"discount"`
		CollectionIds   []string      `json:"collectionIds"`
		Variants        []interface{} `json:"variants"`
		LastUpdated     time.Time     `json:"lastUpdated"`
		CreatedDate     time.Time     `json:"createdDate"`
		Ribbon          string        `json:"ribbon"`
		ExportProductId string        `json:"exportProductId"`
	} `json:"products"`
	Metadata struct {
		Items  int `json:"items"`
		Offset int `json:"offset"`
	} `json:"metadata"`
	TotalResults int `json:"totalResults"`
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

type salesChannels struct {
	Items []struct {
		ChannelCode                          string `json:"channel_code"`
		ChannelName                          string `json:"channel_name"`
		IsActive                             bool   `json:"is_active"`
		IsDefault                            bool   `json:"is_default"`
		IsOnline                             bool   `json:"is_online"`
		IsOffline                            bool   `json:"is_offline"`
		IsOnlineOnly                         bool   `json:"is_online_only"`
		IsOfflineOnly                        bool   `json:"is_offline_only"`
		IsOfflineSynced                      bool   `json:"is_offline_synced"`
		IsOfflineSyncing                     bool   `json:"is_offline_syncing"`
		IsOfflineSyncingFailed               bool   `json:"is_offline_syncing_failed"`
		IsOfflineSyncingFailedMessage        string `json:"is_offline_syncing_failed_message"`
		IsOfflineSyncingFailedCode           string `json:"is_offline_syncing_failed_code"`
		IsOfflineSyncingFailedTrace          string `json:"is_offline_syncing_failed_trace"`
		IsOfflineSyncingFailedTraceHash      string `json:"is_offline_syncing_failed_trace_hash"`
		IsOfflineSyncingFailedTraceHashShort string `json:"is_offline_syncing_failed_trace_hash_short"`
	} `json:"items"`
	channelsInfo struct {
		ChannelCode     string `json:"channel_code"`
		ChannelName     string `json:"channel_name"`
		IsActive        bool   `json:"is_active"`
		IsDefault       bool   `json:"is_default"`
		IsOnline        bool   `json:"is_online"`
		IsOffline       bool   `json:"is_offline"`
		IsOnlineOnly    bool   `json:"is_online_only"`
		IsOfflineOnly   bool   `json:"is_offline_only"`
		IsOfflineSynced bool   `json:"is_offline_synced"`
	}
}

type salesOrders struct {
	Items []struct {
		EntityID                 int         `json:"entity_id"`
		State                    string      `json:"state"`
		Status                   string      `json:"status"`
		CouponCode               interface{} `json:"coupon_code"`
		ProtectCode              interface{} `json:"protect_code"`
		ShippingDescription      string      `json:"shipping_description"`
		IsVirtual                bool        `json:"is_virtual"`
		StoreID                  int         `json:"store_id"`
		CustomerID               int         `json:"customer_id"`
		BaseDiscountAmount       float64     `json:"base_discount_amount"`
		BaseDiscountCanceled     float64     `json:"base_discount_canceled"`
		BaseDiscountInvoiced     float64     `json:"base_discount_invoiced"`
		BaseDiscountRefunded     float64     `json:"base_discount_refunded"`
		BaseGrandTotal           float64     `json:"base_grand_total"`
		BaseShippingAmount       float64     `json:"base_shipping_amount"`
		BaseShippingCanceled     float64     `json:"base_shipping_canceled"`
		BaseShippingInvoiced     float64     `json:"base_shipping_invoiced"`
		BaseShippingRefunded     float64     `json:"base_shipping_refunded"`
		BaseShippingTaxAmount    float64     `json:"base_shipping_tax_amount"`
		BaseShippingTaxRefunded  float64     `json:"base_shipping_tax_refunded"`
		BaseSubtotal             float64     `json:"base_subtotal"`
		BaseSubtotalCanceled     float64     `json:"base_subtotal_canceled"`
		BaseSubtotalInvoiced     float64     `json:"base_subtotal_invoiced"`
		BaseSubtotalRefunded     float64     `json:"base_subtotal_refunded"`
		BaseTaxAmount            float64     `json:"base_tax_amount"`
		BaseTaxCanceled          float64     `json:"base_tax_canceled"`
		BaseTaxInvoiced          float64     `json:"base_tax_invoiced"`
		BaseTaxRefunded          float64     `json:"base_tax_refunded"`
		BaseToGlobalRate         float64     `json:"base_to_global_rate"`
		BaseToOrderRate          float64     `json:"base_to_order_rate"`
		BaseTotalCanceled        float64     `json:"base_total_canceled"`
		BaseTotalInvoiced        float64     `json:"base_total_invoiced"`
		BaseTotalInvoicedCost    float64     `json:"base_total_invoiced_cost"`
		BaseTotalOfflineRefunded float64     `json:"base_total_offline_refunded"`
		BaseTotalOnlineRefunded  float64     `json:"base_total_online_refunded"`
		BaseTotalPaid            float64     `json:"base_total_paid"`
		BaseTotalQtyOrdered      float64     `json:"base_total_qty_ordered"`
		BaseTotalRefunded        float64     `json:"base_total_refunded"`
		DiscountAmount           float64     `json:"discount_amount"`
		DiscountCanceled         float64     `json:"discount_canceled"`
		DiscountInvoiced         float64     `json:"discount_invoiced"`
		DiscountRefunded         float64     `json:"discount_refunded"`
		GrandTotal               float64     `json:"grand_total"`
		ShippingAmount           float64     `json:"shipping_amount"`
		ShippingCanceled         float64     `json:"shipping_canceled"`

		ShippingInvoiced          float64 `json:"shipping_invoiced"`
		ShippingRefunded          float64 `json:"shipping_refunded"`
		ShippingTaxAmount         float64 `json:"shipping_tax_amount"`
		ShippingTaxRefunded       float64 `json:"shipping_tax_refunded"`
		StoreToBaseRate           float64 `json:"store_to_base_rate"`
		StoreToOrderRate          float64 `json:"store_to_order_rate"`
		Subtotal                  float64 `json:"subtotal"`
		SubtotalCanceled          float64 `json:"subtotal_canceled"`
		SubtotalInvoiced          float64 `json:"subtotal_invoiced"`
		SubtotalRefunded          float64 `json:"subtotal_refunded"`
		TaxAmount                 float64 `json:"tax_amount"`
		TaxCanceled               float64 `json:"tax_canceled"`
		TaxInvoiced               float64 `json:"tax_invoiced"`
		TaxRefunded               float64 `json:"tax_refunded"`
		TotalCanceled             float64 `json:"total_canceled"`
		TotalInvoiced             float64 `json:"total_invoiced"`
		TotalOfflineRefunded      float64 `json:"total_offline_refunded"`
		TotalOnlineRefunded       float64 `json:"total_online_refunded"`
		TotalPaid                 float64 `json:"total_paid"`
		TotalQtyOrdered           float64 `json:"total_qty_ordered"`
		TotalRefunded             float64 `json:"total_refunded"`
		CanShipPartially          int     `json:"can_ship_partially"`
		CanShipPartiallyItem      int     `json:"can_ship_partially_item"`
		CustomerIsGuest           int     `json:"customer_is_guest"`
		CustomerNoteNotify        int     `json:"customer_note_notify"`
		BillingAddressID          int     `json:"billing_address_id"`
		CustomerGroupID           int     `json:"customer_group_id"`
		EditIncrement             int     `json:"edit_increment"`
		EmailSent                 int     `json:"email_sent"`
		ForcedShipmentWithInvoice int     `json:"forced_shipment_with_invoice"`
		PaymentAuthExpiration     int     `json:"payment_auth_expiration"`
		QuoteAddressID            int     `json:"quote_address_id"`
		QuoteID                   int     `json:"quote_id"`
		ShippingAddressID         int     `json:"shipping_address_id"`
		TotalItemCount            int     `json:"total_item_count"`
		Weight                    int     `json:"weight"`
	}
}

type productVariants struct {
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
	Sku                string  `json:"sku"`
	SmallThumbnailUrl  string  `json:"smallThumbnailUrl,omitempty"`
	HdThumbnailUrl     string  `json:"hdThumbnailUrl,omitempty"`
	ThumbnailUrl       string  `json:"thumbnailUrl,omitempty"`
	ImageUrl           string  `json:"imageUrl,omitempty"`
	OriginalImageUrl   string  `json:"originalImageUrl,omitempty"`
	Quantity           int     `json:"quantity"`
	Unlimited          bool    `json:"unlimited"`
	IsShippingRequired bool    `json:"isShippingRequired,omitempty"`
	Price              float64 `json:"price,omitempty"`
	WholesalePrices    []struct {
		Quantity int     `json:"quantity"`
		Price    float64 `json:"price"`
	} `json:"wholesalePrices,omitempty"`
	WarningLimit   int     `json:"warningLimit"`
	CompareToPrice float64 `json:"compareToPrice,omitempty"`
	CostPrice      int     `json:"costPrice,omitempty"`
	Attributes     []struct {
		Id    int    `json:"id"`
		Name  string `json:"name"`
		Value string `json:"value"`
		Show  string `json:"show"`
		Type  string `json:"type"`
	} `json:"attributes,omitempty"`
	DefaultDisplayedPrice          float64 `json:"defaultDisplayedPrice"`
	DefaultDisplayedPriceFormatted string  `json:"defaultDisplayedPriceFormatted"`
}

type pushVariants struct {
	Id          int
	Name        string
	Price       float64
	Channel     string
	Quantity    int
	Sku         string
	Description string
}

type search struct {
	Time    time.Time
	QueryIn string
}

type Channels struct {
	QueryIn string
	Time    time.Time
}

type User struct {
	Firstname string
	Lastname  string
	Age       int
}

type AccessCode struct {
	AccessCode string
}

type storeAccessToken struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	StoreId     int    `json:"store_id"`
	Email       string `json:"email"`
	PublicToken string `json:"public_token"`
}

type MagentoOrders struct {
	Items []struct {
		AppliedRuleIds                          string  `json:"applied_rule_ids,omitempty"`
		BaseCurrencyCode                        string  `json:"base_currency_code"`
		BaseDiscountAmount                      int     `json:"base_discount_amount"`
		BaseDiscountInvoiced                    int     `json:"base_discount_invoiced,omitempty"`
		BaseGrandTotal                          float64 `json:"base_grand_total"`
		BaseDiscountTaxCompensationAmount       int     `json:"base_discount_tax_compensation_amount"`
		BaseDiscountTaxCompensationInvoiced     int     `json:"base_discount_tax_compensation_invoiced,omitempty"`
		BaseShippingAmount                      int     `json:"base_shipping_amount"`
		BaseShippingDiscountAmount              int     `json:"base_shipping_discount_amount"`
		BaseShippingDiscountTaxCompensationAmnt int     `json:"base_shipping_discount_tax_compensation_amnt"`
		BaseShippingInclTax                     int     `json:"base_shipping_incl_tax"`
		BaseShippingInvoiced                    int     `json:"base_shipping_invoiced,omitempty"`
		BaseShippingTaxAmount                   int     `json:"base_shipping_tax_amount"`
		BaseSubtotal                            int     `json:"base_subtotal"`
		BaseSubtotalInclTax                     float64 `json:"base_subtotal_incl_tax"`
		BaseSubtotalInvoiced                    int     `json:"base_subtotal_invoiced,omitempty"`
		BaseTaxAmount                           float64 `json:"base_tax_amount"`
		BaseTaxInvoiced                         float64 `json:"base_tax_invoiced,omitempty"`
		BaseTotalDue                            int     `json:"base_total_due"`
		BaseTotalInvoiced                       float64 `json:"base_total_invoiced,omitempty"`
		BaseTotalInvoicedCost                   int     `json:"base_total_invoiced_cost,omitempty"`
		BaseTotalPaid                           float64 `json:"base_total_paid,omitempty"`
		BaseToGlobalRate                        int     `json:"base_to_global_rate"`
		BaseToOrderRate                         int     `json:"base_to_order_rate"`
		BillingAddressId                        int     `json:"billing_address_id"`
		CreatedAt                               string  `json:"created_at"`
		CustomerDob                             string  `json:"customer_dob,omitempty"`
		CustomerEmail                           string  `json:"customer_email"`
		CustomerFirstname                       string  `json:"customer_firstname"`
		CustomerGender                          int     `json:"customer_gender,omitempty"`
		CustomerGroupId                         int     `json:"customer_group_id,omitempty"`
		CustomerId                              int     `json:"customer_id,omitempty"`
		CustomerIsGuest                         int     `json:"customer_is_guest"`
		CustomerLastname                        string  `json:"customer_lastname"`
		CustomerNoteNotify                      int     `json:"customer_note_notify"`
		DiscountAmount                          int     `json:"discount_amount"`
		DiscountInvoiced                        int     `json:"discount_invoiced,omitempty"`
		EntityId                                int     `json:"entity_id"`
		GlobalCurrencyCode                      string  `json:"global_currency_code"`
		GrandTotal                              float64 `json:"grand_total"`
		DiscountTaxCompensationAmount           int     `json:"discount_tax_compensation_amount"`
		DiscountTaxCompensationInvoiced         int     `json:"discount_tax_compensation_invoiced,omitempty"`
		IncrementId                             string  `json:"increment_id"`
		IsVirtual                               int     `json:"is_virtual"`
		OrderCurrencyCode                       string  `json:"order_currency_code"`
		ProtectCode                             string  `json:"protect_code"`
		QuoteId                                 int     `json:"quote_id"`
		ShippingAmount                          int     `json:"shipping_amount"`
		ShippingDescription                     string  `json:"shipping_description"`
		ShippingDiscountAmount                  int     `json:"shipping_discount_amount"`
		ShippingDiscountTaxCompensationAmount   int     `json:"shipping_discount_tax_compensation_amount"`
		ShippingInclTax                         int     `json:"shipping_incl_tax"`
		ShippingInvoiced                        int     `json:"shipping_invoiced,omitempty"`
		ShippingTaxAmount                       int     `json:"shipping_tax_amount"`
		State                                   string  `json:"state"`
		Status                                  string  `json:"status"`
		StoreCurrencyCode                       string  `json:"store_currency_code"`
		StoreId                                 int     `json:"store_id"`
		StoreName                               string  `json:"store_name"`
		StoreToBaseRate                         int     `json:"store_to_base_rate"`
		StoreToOrderRate                        int     `json:"store_to_order_rate"`
		Subtotal                                int     `json:"subtotal"`
		SubtotalInclTax                         float64 `json:"subtotal_incl_tax"`
		SubtotalInvoiced                        int     `json:"subtotal_invoiced,omitempty"`
		TaxAmount                               float64 `json:"tax_amount"`
		TaxInvoiced                             float64 `json:"tax_invoiced,omitempty"`
		TotalDue                                int     `json:"total_due"`
		TotalInvoiced                           float64 `json:"total_invoiced,omitempty"`
		TotalItemCount                          int     `json:"total_item_count"`
		TotalPaid                               float64 `json:"total_paid,omitempty"`
		TotalQtyOrdered                         int     `json:"total_qty_ordered"`
		UpdatedAt                               string  `json:"updated_at"`
		Weight                                  int     `json:"weight"`
		Items                                   []struct {
			AmountRefunded                      int     `json:"amount_refunded"`
			AppliedRuleIds                      string  `json:"applied_rule_ids,omitempty"`
			BaseAmountRefunded                  int     `json:"base_amount_refunded"`
			BaseDiscountAmount                  int     `json:"base_discount_amount"`
			BaseDiscountInvoiced                int     `json:"base_discount_invoiced"`
			BaseDiscountTaxCompensationAmount   int     `json:"base_discount_tax_compensation_amount"`
			BaseDiscountTaxCompensationInvoiced int     `json:"base_discount_tax_compensation_invoiced,omitempty"`
			BaseOriginalPrice                   int     `json:"base_original_price"`
			BasePrice                           int     `json:"base_price"`
			BasePriceInclTax                    float64 `json:"base_price_incl_tax"`
			BaseRowInvoiced                     int     `json:"base_row_invoiced"`
			BaseRowTotal                        int     `json:"base_row_total"`
			BaseRowTotalInclTax                 float64 `json:"base_row_total_incl_tax"`
			BaseTaxAmount                       float64 `json:"base_tax_amount"`
			BaseTaxInvoiced                     float64 `json:"base_tax_invoiced"`
			CreatedAt                           string  `json:"created_at"`
			DiscountAmount                      int     `json:"discount_amount"`
			DiscountInvoiced                    int     `json:"discount_invoiced"`
			DiscountPercent                     int     `json:"discount_percent"`
			FreeShipping                        int     `json:"free_shipping"`
			DiscountTaxCompensationAmount       int     `json:"discount_tax_compensation_amount"`
			DiscountTaxCompensationInvoiced     int     `json:"discount_tax_compensation_invoiced,omitempty"`
			IsQtyDecimal                        int     `json:"is_qty_decimal"`
			ItemId                              int     `json:"item_id"`
			Name                                string  `json:"name"`
			NoDiscount                          int     `json:"no_discount"`
			OrderId                             int     `json:"order_id"`
			OriginalPrice                       int     `json:"original_price"`
			Price                               int     `json:"price"`
			PriceInclTax                        float64 `json:"price_incl_tax"`
			ProductId                           int     `json:"product_id"`
			ProductType                         string  `json:"product_type"`
			QtyCanceled                         int     `json:"qty_canceled"`
			QtyInvoiced                         int     `json:"qty_invoiced"`
			QtyOrdered                          int     `json:"qty_ordered"`
			QtyRefunded                         int     `json:"qty_refunded"`
			QtyShipped                          int     `json:"qty_shipped"`
			RowInvoiced                         int     `json:"row_invoiced"`
			RowTotal                            int     `json:"row_total"`
			RowTotalInclTax                     float64 `json:"row_total_incl_tax"`
			RowWeight                           int     `json:"row_weight"`
			Sku                                 string  `json:"sku"`
			StoreId                             int     `json:"store_id"`
			TaxAmount                           float64 `json:"tax_amount"`
			TaxInvoiced                         float64 `json:"tax_invoiced"`
			TaxPercent                          float64 `json:"tax_percent"`
			UpdatedAt                           string  `json:"updated_at"`
			Weight                              int     `json:"weight,omitempty"`
			ProductOption                       struct {
				ExtensionAttributes struct {
					ConfigurableItemOptions []struct {
						OptionId    string `json:"option_id"`
						OptionValue int    `json:"option_value"`
					} `json:"configurable_item_options"`
				} `json:"extension_attributes"`
			} `json:"product_option,omitempty"`
			BaseDiscountRefunded                int     `json:"base_discount_refunded,omitempty"`
			BaseDiscountTaxCompensationRefunded int     `json:"base_discount_tax_compensation_refunded,omitempty"`
			BaseTaxRefunded                     float64 `json:"base_tax_refunded,omitempty"`
			DiscountRefunded                    int     `json:"discount_refunded,omitempty"`
			DiscountTaxCompensationRefunded     int     `json:"discount_tax_compensation_refunded,omitempty"`
			TaxRefunded                         float64 `json:"tax_refunded,omitempty"`
			WeeeTaxApplied                      string  `json:"weee_tax_applied,omitempty"`
			IsVirtual                           int     `json:"is_virtual,omitempty"`
			QuoteItemId                         int     `json:"quote_item_id,omitempty"`
		} `json:"items"`
		BillingAddress struct {
			AddressType       string   `json:"address_type"`
			City              string   `json:"city"`
			CountryId         string   `json:"country_id"`
			CustomerAddressId int      `json:"customer_address_id,omitempty"`
			Email             string   `json:"email"`
			EntityId          int      `json:"entity_id"`
			Firstname         string   `json:"firstname"`
			Lastname          string   `json:"lastname"`
			ParentId          int      `json:"parent_id"`
			Postcode          string   `json:"postcode"`
			Region            string   `json:"region,omitempty"`
			RegionCode        string   `json:"region_code,omitempty"`
			RegionId          int      `json:"region_id,omitempty"`
			Street            []string `json:"street"`
			Telephone         string   `json:"telephone"`
			Company           string   `json:"company,omitempty"`
		} `json:"billing_address"`
		Payment struct {
			AccountStatus         interface{} `json:"account_status"`
			AdditionalInformation []string    `json:"additional_information"`
			AmountOrdered         float64     `json:"amount_ordered"`
			AmountPaid            float64     `json:"amount_paid,omitempty"`
			BaseAmountOrdered     float64     `json:"base_amount_ordered"`
			BaseAmountPaid        float64     `json:"base_amount_paid,omitempty"`
			BaseShippingAmount    int         `json:"base_shipping_amount"`
			BaseShippingCaptured  int         `json:"base_shipping_captured,omitempty"`
			CcLast4               interface{} `json:"cc_last4"`
			EntityId              int         `json:"entity_id"`
			Method                string      `json:"method"`
			ParentId              int         `json:"parent_id"`
			ShippingAmount        int         `json:"shipping_amount"`
			ShippingCaptured      int         `json:"shipping_captured,omitempty"`
			AmountRefunded        float64     `json:"amount_refunded,omitempty"`
			BaseAmountRefunded    float64     `json:"base_amount_refunded,omitempty"`
			BaseShippingRefunded  int         `json:"base_shipping_refunded,omitempty"`
			ShippingRefunded      int         `json:"shipping_refunded,omitempty"`
			CcExpYear             string      `json:"cc_exp_year,omitempty"`
			CcSsStartMonth        string      `json:"cc_ss_start_month,omitempty"`
			CcSsStartYear         string      `json:"cc_ss_start_year,omitempty"`
		} `json:"payment"`
		StatusHistories []struct {
			Comment            string `json:"comment"`
			CreatedAt          string `json:"created_at"`
			EntityId           int    `json:"entity_id"`
			EntityName         string `json:"entity_name"`
			IsCustomerNotified int    `json:"is_customer_notified"`
			IsVisibleOnFront   int    `json:"is_visible_on_front"`
			ParentId           int    `json:"parent_id"`
			Status             string `json:"status"`
		} `json:"status_histories"`
		ExtensionAttributes struct {
			ShippingAssignments []struct {
				Shipping struct {
					Address struct {
						AddressType       string   `json:"address_type"`
						City              string   `json:"city"`
						CountryId         string   `json:"country_id"`
						CustomerAddressId int      `json:"customer_address_id,omitempty"`
						Email             string   `json:"email"`
						EntityId          int      `json:"entity_id"`
						Firstname         string   `json:"firstname"`
						Lastname          string   `json:"lastname"`
						ParentId          int      `json:"parent_id"`
						Postcode          string   `json:"postcode"`
						Region            string   `json:"region,omitempty"`
						RegionCode        string   `json:"region_code,omitempty"`
						RegionId          int      `json:"region_id,omitempty"`
						Street            []string `json:"street"`
						Telephone         string   `json:"telephone"`
						Company           string   `json:"company,omitempty"`
					} `json:"address"`
					Method string `json:"method"`
					Total  struct {
						BaseShippingAmount                      int `json:"base_shipping_amount"`
						BaseShippingDiscountAmount              int `json:"base_shipping_discount_amount"`
						BaseShippingDiscountTaxCompensationAmnt int `json:"base_shipping_discount_tax_compensation_amnt"`
						BaseShippingInclTax                     int `json:"base_shipping_incl_tax"`
						BaseShippingInvoiced                    int `json:"base_shipping_invoiced,omitempty"`
						BaseShippingTaxAmount                   int `json:"base_shipping_tax_amount"`
						ShippingAmount                          int `json:"shipping_amount"`
						ShippingDiscountAmount                  int `json:"shipping_discount_amount"`
						ShippingDiscountTaxCompensationAmount   int `json:"shipping_discount_tax_compensation_amount"`
						ShippingInclTax                         int `json:"shipping_incl_tax"`
						ShippingInvoiced                        int `json:"shipping_invoiced,omitempty"`
						ShippingTaxAmount                       int `json:"shipping_tax_amount"`
						BaseShippingRefunded                    int `json:"base_shipping_refunded,omitempty"`
						BaseShippingTaxRefunded                 int `json:"base_shipping_tax_refunded,omitempty"`
						ShippingRefunded                        int `json:"shipping_refunded,omitempty"`
						ShippingTaxRefunded                     int `json:"shipping_tax_refunded,omitempty"`
					} `json:"total"`
				} `json:"shipping"`
				Items []struct {
					AmountRefunded                      int     `json:"amount_refunded"`
					AppliedRuleIds                      string  `json:"applied_rule_ids,omitempty"`
					BaseAmountRefunded                  int     `json:"base_amount_refunded"`
					BaseDiscountAmount                  int     `json:"base_discount_amount"`
					BaseDiscountInvoiced                int     `json:"base_discount_invoiced"`
					BaseDiscountTaxCompensationAmount   int     `json:"base_discount_tax_compensation_amount"`
					BaseDiscountTaxCompensationInvoiced int     `json:"base_discount_tax_compensation_invoiced,omitempty"`
					BaseOriginalPrice                   int     `json:"base_original_price"`
					BasePrice                           int     `json:"base_price"`
					BasePriceInclTax                    float64 `json:"base_price_incl_tax"`
					BaseRowInvoiced                     int     `json:"base_row_invoiced"`
					BaseRowTotal                        int     `json:"base_row_total"`
					BaseRowTotalInclTax                 float64 `json:"base_row_total_incl_tax"`
					BaseTaxAmount                       float64 `json:"base_tax_amount"`
					BaseTaxInvoiced                     float64 `json:"base_tax_invoiced"`
					CreatedAt                           string  `json:"created_at"`
					DiscountAmount                      int     `json:"discount_amount"`
					DiscountInvoiced                    int     `json:"discount_invoiced"`
					DiscountPercent                     int     `json:"discount_percent"`
					FreeShipping                        int     `json:"free_shipping"`
					DiscountTaxCompensationAmount       int     `json:"discount_tax_compensation_amount"`
					DiscountTaxCompensationInvoiced     int     `json:"discount_tax_compensation_invoiced,omitempty"`
					IsQtyDecimal                        int     `json:"is_qty_decimal"`
					ItemId                              int     `json:"item_id"`
					Name                                string  `json:"name"`
					NoDiscount                          int     `json:"no_discount"`
					OrderId                             int     `json:"order_id"`
					OriginalPrice                       int     `json:"original_price"`
					Price                               int     `json:"price"`
					PriceInclTax                        float64 `json:"price_incl_tax"`
					ProductId                           int     `json:"product_id"`
					ProductType                         string  `json:"product_type"`
					QtyCanceled                         int     `json:"qty_canceled"`
					QtyInvoiced                         int     `json:"qty_invoiced"`
					QtyOrdered                          int     `json:"qty_ordered"`
					QtyRefunded                         int     `json:"qty_refunded"`
					QtyShipped                          int     `json:"qty_shipped"`
					RowInvoiced                         int     `json:"row_invoiced"`
					RowTotal                            int     `json:"row_total"`
					RowTotalInclTax                     float64 `json:"row_total_incl_tax"`
					RowWeight                           int     `json:"row_weight"`
					Sku                                 string  `json:"sku"`
					StoreId                             int     `json:"store_id"`
					TaxAmount                           float64 `json:"tax_amount"`
					TaxInvoiced                         float64 `json:"tax_invoiced"`
					TaxPercent                          float64 `json:"tax_percent"`
					UpdatedAt                           string  `json:"updated_at"`
					Weight                              int     `json:"weight,omitempty"`
					ProductOption                       struct {
						ExtensionAttributes struct {
							ConfigurableItemOptions []struct {
								OptionId    string `json:"option_id"`
								OptionValue int    `json:"option_value"`
							} `json:"configurable_item_options"`
						} `json:"extension_attributes"`
					} `json:"product_option,omitempty"`
					BaseDiscountRefunded                int     `json:"base_discount_refunded,omitempty"`
					BaseDiscountTaxCompensationRefunded int     `json:"base_discount_tax_compensation_refunded,omitempty"`
					BaseTaxRefunded                     float64 `json:"base_tax_refunded,omitempty"`
					DiscountRefunded                    int     `json:"discount_refunded,omitempty"`
					DiscountTaxCompensationRefunded     int     `json:"discount_tax_compensation_refunded,omitempty"`
					TaxRefunded                         float64 `json:"tax_refunded,omitempty"`
					WeeeTaxApplied                      string  `json:"weee_tax_applied,omitempty"`
					IsVirtual                           int     `json:"is_virtual,omitempty"`
					QuoteItemId                         int     `json:"quote_item_id,omitempty"`
				} `json:"items"`
			} `json:"shipping_assignments"`
			PaymentAdditionalInfo []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"payment_additional_info"`
			AppliedTaxes []struct {
				Code       string  `json:"code"`
				Title      string  `json:"title"`
				Percent    float64 `json:"percent"`
				Amount     float64 `json:"amount"`
				BaseAmount float64 `json:"base_amount"`
			} `json:"applied_taxes"`
			ItemAppliedTaxes []struct {
				Type         string `json:"type"`
				AppliedTaxes []struct {
					Code       string  `json:"code"`
					Title      string  `json:"title"`
					Percent    float64 `json:"percent"`
					Amount     float64 `json:"amount"`
					BaseAmount float64 `json:"base_amount"`
				} `json:"applied_taxes"`
			} `json:"item_applied_taxes"`
			ConvertingFromQuote bool `json:"converting_from_quote,omitempty"`
		} `json:"extension_attributes"`
		AdjustmentNegative                  int     `json:"adjustment_negative,omitempty"`
		AdjustmentPositive                  int     `json:"adjustment_positive,omitempty"`
		BaseAdjustmentNegative              int     `json:"base_adjustment_negative,omitempty"`
		BaseAdjustmentPositive              int     `json:"base_adjustment_positive,omitempty"`
		BaseDiscountRefunded                int     `json:"base_discount_refunded,omitempty"`
		BaseDiscountTaxCompensationRefunded int     `json:"base_discount_tax_compensation_refunded,omitempty"`
		BaseShippingRefunded                int     `json:"base_shipping_refunded,omitempty"`
		BaseShippingTaxRefunded             int     `json:"base_shipping_tax_refunded,omitempty"`
		BaseSubtotalRefunded                int     `json:"base_subtotal_refunded,omitempty"`
		BaseTaxRefunded                     float64 `json:"base_tax_refunded,omitempty"`
		BaseTotalOfflineRefunded            float64 `json:"base_total_offline_refunded,omitempty"`
		BaseTotalRefunded                   float64 `json:"base_total_refunded,omitempty"`
		DiscountRefunded                    int     `json:"discount_refunded,omitempty"`
		DiscountTaxCompensationRefunded     int     `json:"discount_tax_compensation_refunded,omitempty"`
		ShippingRefunded                    int     `json:"shipping_refunded,omitempty"`
		ShippingTaxRefunded                 int     `json:"shipping_tax_refunded,omitempty"`
		SubtotalRefunded                    int     `json:"subtotal_refunded,omitempty"`
		TaxRefunded                         float64 `json:"tax_refunded,omitempty"`
		TotalOfflineRefunded                float64 `json:"total_offline_refunded,omitempty"`
		TotalRefunded                       float64 `json:"total_refunded,omitempty"`
		EmailSent                           int     `json:"email_sent,omitempty"`
		RemoteIp                            string  `json:"remote_ip,omitempty"`
	} `json:"items"`
	SearchCriteria struct {
		FilterGroups []interface{} `json:"filter_groups"`
		PageSize     int           `json:"page_size"`
	} `json:"search_criteria"`
	TotalCount int `json:"total_count"`
}
type WixInventory struct {
	InventoryItem struct {
		Id            string `json:"id"`
		ExternalId    string `json:"externalId"`
		ProductId     string `json:"productId"`
		TrackQuantity bool   `json:"trackQuantity"`
		Variants      []struct {
			VariantId string `json:"variantId"`
			InStock   bool   `json:"inStock"`
			Quantity  int    `json:"quantity"`
		} `json:"variants"`
		LastUpdated time.Time `json:"lastUpdated"`
		NumericId   string    `json:"numericId"`
	} `json:"inventoryItem"`
}

type Products struct {
	Time     time.Time
	QueryIn  string
	Products []Product
}

type WixOauth struct {
	RefreshToken string `json:"refresh_token"`
	AccessToken  string `json:"access_token"`
}

func getWixTokens(wixCode string) string {
	url := "https://www.wixapis.com/oauth/access"
	method := "POST"

	//Json payload for POST request

	type bodyPayload struct {
		GrantType    string `json:"grant_type"`
		ClientId     string `json:"client_id"`
		Code         string `json:"code"`
		ClientSecret string `json:"client_secret"`
	}

	payload := bodyPayload{
		GrantType:    "authorization_code",
		ClientId:     "250142eb-051f-44c2-a209-43229b74c05e",
		Code:         wixCode,
		ClientSecret: "b78bd781-ffaa-4baf-952e-5df62f396304",
	}

	//payload := strings.NewReader(`{
	//   "grant_type": "authorization_code",
	//   "client_id": 250142eb-051f-44c2-a209-43229b74c05e,
	//   "client_secret": b78bd781-ffaa-4baf-952e-5df62f396304,
	//   "code": "` + wixCode + `",
	//}`)
	//convert payload to json
	bodyLoaded, err := json.Marshal(payload)

	log.Println("PAYLOAD: ", bodyLoaded)
	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewReader(bodyLoaded))

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	fmt.Println("BODY: ", string(body))
	log.Println("REQ: ", req)

	var Tokens WixOauth
	err = json.Unmarshal(body, &Tokens)
	if err != nil {
		log.Println("ERROR: ", err)
		return ""
	}
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	//Prepare statement for inserting data

	_, err = db.Exec(`INSERT INTO access_tokens (access_token, refresh_token) VALUES (?, ?)`, Tokens.AccessToken, Tokens.RefreshToken)
	if err != nil {
		panic(err.Error())
	} else {
		log.Println("Tokens stored in database")
		log.Println("Tokens: ", Tokens)
	}

	return string(body)
}

type shopifyProducts struct {
	Products []struct {
		Id                int64     `json:"id"`
		Title             string    `json:"title"`
		BodyHtml          string    `json:"body_html"`
		Vendor            string    `json:"vendor"`
		ProductType       string    `json:"product_type"`
		CreatedAt         time.Time `json:"created_at"`
		Handle            string    `json:"handle"`
		UpdatedAt         time.Time `json:"updated_at"`
		PublishedAt       time.Time `json:"published_at"`
		TemplateSuffix    string    `json:"template_suffix"`
		Status            string    `json:"status"`
		PublishedScope    string    `json:"published_scope"`
		Tags              string    `json:"tags"`
		AdminGraphqlApiId string    `json:"admin_graphql_api_id"`
		Variants          []struct {
			ProductId            int64       `json:"product_id"`
			Id                   int64       `json:"id"`
			Title                string      `json:"title"`
			Price                string      `json:"price"`
			Sku                  string      `json:"sku"`
			Position             int         `json:"position"`
			InventoryPolicy      string      `json:"inventory_policy"`
			CompareAtPrice       string      `json:"compare_at_price"`
			FulfillmentService   string      `json:"fulfillment_service"`
			InventoryManagement  string      `json:"inventory_management"`
			Option1              string      `json:"option1"`
			Option2              interface{} `json:"option2"`
			Option3              interface{} `json:"option3"`
			CreatedAt            time.Time   `json:"created_at"`
			UpdatedAt            time.Time   `json:"updated_at"`
			Taxable              bool        `json:"taxable"`
			Barcode              string      `json:"barcode"`
			Grams                int         `json:"grams"`
			ImageId              interface{} `json:"image_id"`
			Weight               float64     `json:"weight"`
			WeightUnit           string      `json:"weight_unit"`
			InventoryItemId      int64       `json:"inventory_item_id"`
			InventoryQuantity    int         `json:"inventory_quantity"`
			OldInventoryQuantity int         `json:"old_inventory_quantity"`
			RequiresShipping     bool        `json:"requires_shipping"`
			AdminGraphqlApiId    string      `json:"admin_graphql_api_id"`
		} `json:"variants"`
		Options []struct {
			ProductId int64    `json:"product_id"`
			Id        int64    `json:"id"`
			Name      string   `json:"name"`
			Position  int      `json:"position"`
			Values    []string `json:"values"`
		} `json:"options"`
		Images []interface{} `json:"images"`
		Image  interface{}   `json:"image"`
	} `json:"products"`
}

type bobSync struct {
	Id          int
	Name        string
	Price       string
	Channel     string
	Quantity    string
	Sku         string
	Description string
	Image       string
	parent_sku  string
	Variants    pushVariants
}

type Product struct {
	Id          int
	Name        string
	Price       string
	Channel     string
	Quantity    string
	Sku         string
	Description string
	Image       string
}
