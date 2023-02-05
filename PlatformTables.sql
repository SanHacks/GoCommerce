
CREATE TABLE IF NOT EXISTS `GenerateImages` (
`id` int(11) NOT NULL AUTO_INCREMENT,
`created` int(11) NOT NULL,
`url` varchar(255) NOT NULL,
PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `jokes` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `type` varchar(255) NOT NULL,
    `setup` varchar(255) NOT NULL,
    `punchline` varchar(255) NOT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `RonSwan` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `quote` varchar(255) NOT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;

CREATE TABLE IF NOT EXISTS `products` (
    `id` int(11) NOT NULL,
    `sku` varchar(255) NOT NULL,
    `name` varchar(255) NOT NULL,
    `attribute_set_id` int(11) NOT NULL,
    `price` int(11) NOT NULL,
    `status` int(11) NOT NULL,
    `visibility` int(11) NOT NULL,
    `type_id` varchar(255) NOT NULL,
    `created_at` varchar(255) NOT NULL,
    `updated_at` varchar(255) NOT NULL,
    `extension_attributes` varchar(255) NOT NULL,
    `product_links` varchar(255) NOT NULL,
    `options` varchar(255) NOT NULL,
    `media_gallery_entries` varchar(255) NOT NULL,
    `tier_prices` varchar(255) NOT NULL,
    `custom_attributes` varchar(255) NOT NULL,
    `weight` int(11) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


CREATE TABLE IF NOT EXISTS `ecwid_products` (
    `id` int(11) NOT NULL AUTO_INCREMENT,
    `productID` int(11) NOT NULL,
    `sku` varchar(255) NOT NULL,
    `name` varchar(255) NOT NULL,
    `price` int(11) NOT NULL,
    `quantity` int(11) NOT NULL,
    `image` varchar(255) NOT NULL,
    `url` varchar(255) NOT NULL,
    `description` text NOT NULL,
    `category` varchar(255) NOT NULL,
    `category_id` int(11) NOT NULL,
    `brand` varchar(255) NOT NULL,
    `brand_id` int(11) NOT NULL,
    `created_at` varchar(255) NOT NULL,
    `updated_at` varchar(255) NOT NULL,
    `status` int(11) NOT NULL,
    `visibility` int(11) NOT NULL,
    `type_id` varchar(255) NOT NULL,
    `attribute_set_id` int(11) NOT NULL,
    `weight` int(11) NOT NULL,
    `width` int(11) NOT NULL,
    `height` int(11) NOT NULL,
    `length` int(11) NOT NULL,
    `volume` int(11) NOT NULL,
    `shipping_preparation_time` varchar(255) NOT NULL,
    `show_delivery_time_in_storefront` int(11) NOT NULL,
    `show_on_frontpage` int(11) NOT NULL,
    `is_sample_product` int(11) NOT NULL,
    `google_item_condition` varchar(255) NOT NULL,
    `is_gift_card` int(11) NOT NULL,
    `discounts_allowed` int(11) NOT NULL,
    `name_your_price_enabled` int(11) NOT NULL,
    `subscription_allowed` int(11) NOT NULL,
    `one_time_purchase_allowed` int(11) NOT NULL,
    `product_condition` varchar(255) NOT NULL,
    `out_of_stock_visibility_behaviour` varchar(255) NOT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB  DEFAULT CHARSET=utf8 AUTO_INCREMENT=1 ;


    CREATE TABLE IF NOT EXISTS `productVariants` (
     `id` int(11) NOT NULL,
     `combinationNumber` int(11) NOT NULL,
     `options` text NOT NULL,
     `sku` varchar(255) NOT NULL,
     `smallThumbnailUrl` varchar(255) NOT NULL,
     `hdThumbnailUrl` varchar(255) NOT NULL,
     `thumbnailUrl` varchar(255) NOT NULL,
     `imageUrl` varchar(255) NOT NULL,
     `originalImageUrl` varchar(255) NOT NULL,
     `quantity` int(11) NOT NULL,
     `unlimited` tinyint(1) NOT NULL,
     `isShippingRequired` tinyint(1) NOT NULL,
     `price` float NOT NULL,
     `wholesalePrices` text NOT NULL,
     `warningLimit` int(11) NOT NULL,
     `compareToPrice` float NOT NULL,
     `costPrice` int(11) NOT NULL,
     `attributes` text NOT NULL,
     `defaultDisplayedPrice` float NOT NULL,
     `defaultDisplayedPriceFormatted` varchar(255) NOT NULL
    ) ENGINE=InnoDB DEFAULT CHARSET=latin1;
