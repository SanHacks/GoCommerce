
CREATE TABLE IF NOT EXISTS `GenerateImages` (
`id` int(11) NOT NULL AUTO_INCREMENT,
`created` int(11)  DEFAULT NULL,
`url` varchar(255)  DEFAULT NULL,
PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `jokes` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `type` varchar(255)  DEFAULT NULL,
    `setup` varchar(255)  DEFAULT NULL,
    `punchline` varchar(255)  DEFAULT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `RonSwan` (
    `id` int(11)  NOT NULL AUTO_INCREMENT,
    `quote` varchar(255)  DEFAULT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `products` (
    `id` int(11)  DEFAULT NULL,
    `sku` varchar(255)  DEFAULT NULL,
    `name` varchar(255)  DEFAULT NULL,
    `attribute_set_id` int(11)  DEFAULT NULL,
    `price` int(11)  DEFAULT NULL,
    `status` int(11)  DEFAULT NULL,
    `visibility` int(11)  DEFAULT NULL,
    `type_id` varchar(255)  DEFAULT NULL,
    `created_at` varchar(255)  DEFAULT NULL,
    `updated_at` varchar(255)  DEFAULT NULL,
    `extension_attributes` varchar(255)  DEFAULT NULL,
    `product_links` varchar(255)  DEFAULT NULL,
    `options` varchar(255)  DEFAULT NULL,
    `media_gallery_entries` varchar(255)  DEFAULT NULL,
    `tier_prices` varchar(255)  DEFAULT NULL,
    `custom_attributes` varchar(255)  DEFAULT NULL,
    `weight` int(11)  DEFAULT NULL,
    `image` varchar(255)  DEFAULT NULL,
    `small_image` varchar(255)  DEFAULT NULL,
    `thumbnail` varchar(255)  DEFAULT NULL,
    `url_key` varchar(255)  DEFAULT NULL,
    `url_path` varchar(255)  DEFAULT NULL,
    `category_ids` varchar(255)  DEFAULT NULL,
    `description` text  DEFAULT NULL,
    `quantity` int(11)  DEFAULT NULL,
    `has_options` int(11)  DEFAULT NULL,
    `timestamp` varchar(255)  DEFAULT NULL,
                                      primary key (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;



CREATE TABLE IF NOT EXISTS `ecwid_products` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `productID` int(11)  DEFAULT NULL,
    `sku` varchar(255)  DEFAULT NULL,
    `name` varchar(255)  DEFAULT NULL,
    `price` int(11)  DEFAULT NULL,
    `quantity` int(11)  DEFAULT NULL,
    `image` varchar(255)  DEFAULT NULL,
    `url` varchar(255)  DEFAULT NULL,
    `description` text  DEFAULT NULL,
    `category` varchar(255)  DEFAULT NULL,
    `category_id` int(11)  DEFAULT NULL,
    `brand` varchar(255)  DEFAULT NULL,
    `brand_id` int(11)  DEFAULT NULL,
    `created_at` varchar(255)  DEFAULT NULL,
    `updated_at` varchar(255)  DEFAULT NULL,
    `status` int(11)  DEFAULT NULL,
    `visibility` int(11)  DEFAULT NULL,
    `type_id` varchar(255)  DEFAULT NULL,
    `attribute_set_id` int(11)  DEFAULT NULL,
    `weight` int(11)  DEFAULT NULL,
    `width` int(11)  DEFAULT NULL,
    `height` int(11)  DEFAULT NULL,
    `length` int(11)  DEFAULT NULL,
    `volume` int(11)  DEFAULT NULL,
    `shipping_preparation_time` varchar(255)  DEFAULT NULL,
    `show_delivery_time_in_storefront` int(11)  DEFAULT NULL,
    `show_on_frontpage` int(11)  DEFAULT NULL,
    `is_sample_product` int(11)  DEFAULT NULL,
    `google_item_condition` varchar(255)  DEFAULT NULL,
    `is_gift_card` int(11)  DEFAULT NULL,
    `discounts_allowed` int(11)  DEFAULT NULL,
    `name_your_price_enabled` int(11)  DEFAULT NULL,
    `subscription_allowed` int(11)  DEFAULT NULL,
    `one_time_purchase_allowed` int(11)  DEFAULT NULL,
    `product_condition` varchar(255)  DEFAULT NULL,
    `out_of_stock_visibility_behaviour` varchar(255)  DEFAULT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB  DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;


    CREATE TABLE IF NOT EXISTS `productVariants` (
     `id` int(11) DEFAULT NULL,
     `combinationNumber` int(11)  DEFAULT NULL,
     `options` text  DEFAULT NULL,
     `sku` varchar(255)  DEFAULT NULL,
     `smallThumbnailUrl` varchar(255)  DEFAULT NULL,
     `hdThumbnailUrl` varchar(255)  DEFAULT NULL,
     `thumbnailUrl` varchar(255)  DEFAULT NULL,
     `imageUrl` varchar(255)  DEFAULT NULL,
     `originalImageUrl` varchar(255)  DEFAULT NULL,
     `quantity` int(11)  DEFAULT NULL,
     `unlimited` tinyint(1)  DEFAULT NULL,
     `isShippingRequired` tinyint(1)  DEFAULT NULL,
     `price` float  DEFAULT NULL,
     `wholesalePrices` text  DEFAULT NULL,
     `warningLimit` int(11)  DEFAULT NULL,
     `compareToPrice` float  DEFAULT NULL,
     `costPrice` int(11)  DEFAULT NULL,
     `attributes` text  DEFAULT NULL,
     `defaultDisplayedPrice` float  DEFAULT NULL,
     `defaultDisplayedPriceFormatted` varchar(255)  DEFAULT NULL,
     PRIMARY KEY (`id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=latin1;

CREATE TABLE IF NOT EXISTS `store_access_token` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `access_token` varchar(500) DEFAULT NULL,
    `token_type` varchar(255) DEFAULT NULL,
    `scope` text DEFAULT NULL,
    `store_id` int(11) DEFAULT NULL,
    `email` varchar(255) DEFAULT NULL,
    `public_token` varchar(255) DEFAULT NULL,
    `created_at` datetime DEFAULT NULL,
    `updated_at` datetime DEFAULT NULL,
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS `orders` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `increment_id` varchar(50) DEFAULT NULL,
  `state` varchar(50) DEFAULT NULL,
  `status` varchar(50) DEFAULT NULL,
  `coupon_code` varchar(50) DEFAULT NULL,
  `protect_code` varchar(50) DEFAULT NULL,
  `shipping_description` varchar(255) DEFAULT NULL,
  `is_virtual` int(11) DEFAULT NULL,
  `store_id` int(11) DEFAULT NULL,
  `customer_id` int(11) DEFAULT NULL,
  `base_discount_amount` decimal(12,4) DEFAULT NULL,
  `base_discount_canceled` decimal(12,4) DEFAULT NULL,
  `base_discount_invoiced` decimal(12,4) DEFAULT NULL,
  `base_discount_refunded` decimal(12,4) DEFAULT NULL,
  `base_grand_total` decimal(12,4) DEFAULT NULL,
  `base_discount_tax_compensation_amount` decimal(12,4) DEFAULT NULL,
  `base_discount_tax_compensation_invoiced` decimal(12,4) DEFAULT NULL,
  `base_discount_tax_compensation_refunded` decimal(12,4) DEFAULT NULL,
  `base_shipping_amount` decimal(12,4) DEFAULT NULL,
  `base_shipping_canceled` decimal(12,4) DEFAULT NULL,
  `base_shipping_discount_amount` decimal(12,4) DEFAULT NULL,
  `base_shipping_discount_tax_compensation_amnt` decimal(12,4) DEFAULT NULL,
  `base_shipping_incl_tax` decimal(12,4) DEFAULT NULL,
  `base_shipping_invoiced` decimal(12,4) DEFAULT NULL,
  `base_shipping_refunded` decimal(12,4) DEFAULT NULL,
  `base_shipping_tax_amount` decimal(12,4) DEFAULT NULL,
  `base_shipping_tax_refunded` decimal(12,4) DEFAULT NULL,
  `base_subtotal` decimal(12,4) DEFAULT NULL,
  `base_subtotal_canceled` decimal(12,4) DEFAULT NULL,
  `base_subtotal_incl_tax` decimal(12,4) DEFAULT NULL,
  `base_subtotal_invoiced` decimal(12,4) DEFAULT NULL,
  `base_subtotal_refunded` decimal(12,4) DEFAULT NULL,
  `base_tax_amount` decimal(12,4) DEFAULT NULL,
  `shipping_methods` varchar(255) DEFAULT NULL,
  `base_tax_canceled` decimal(12,4) DEFAULT NULL,
  `base_tax_invoiced` decimal(12,4) DEFAULT NULL,
  primary key (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;
