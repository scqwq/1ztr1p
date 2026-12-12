# City and airport data

The embedded city catalog is derived from [AreaCity administrative divisions and city centers](https://github.com/xiangyuecn/AreaCity-JsSpider-StatsGov/releases/tag/2025.251231.260403). It includes prefecture-level divisions, county-level cities, Hong Kong, Macao and cities in Taiwan. The Taiwan entries use approximate city centers where the upstream coordinate is empty. Existing route IDs are retained for older saved journeys. The capital flag affects automatic transfer selection.

City and airport codes use the [OurAirports public-domain catalog](https://ourairports.com/data/) and metropolitan IATA codes for multi-airport cities. Airport positions are used for connection estimates. A city without a mapped airport remains available for itinerary planning and rail queries.

The AreaCity data carries the MIT license, copyright (c) 2019 xiangyuecn. See [the included license](cities.LICENSE).
