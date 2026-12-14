# City and airport data

The embedded city catalog is derived from [AreaCity administrative divisions and city centers](https://github.com/xiangyuecn/AreaCity-JsSpider-StatsGov/releases/tag/2025.251231.260403). It includes prefecture-level divisions, county-level cities, Hong Kong, Macao and cities in Taiwan. The Taiwan entries use approximate city centers where the upstream coordinate is empty. Existing route IDs are retained for older saved journeys. The capital flag affects automatic transfer selection.

City and airport codes use the [OurAirports public-domain catalog](https://ourairports.com/data/) and metropolitan IATA codes for multi-airport cities. Airport positions are used for connection estimates. A city without a mapped airport remains available for itinerary planning and rail queries.

The AreaCity data carries the MIT license, copyright (c) 2019 xiangyuecn. See [the included license](cities.LICENSE).

## Flight lookup audit (2026-12-14)

The final field in cities.csv is a **search** code. airports.csv stores physical IATA identifiers with longitude and latitude. The embedded tables are loaded once. The VariFlight tool list has a city-price query but no city-to-airport directory. A blank field means no verified local lookup, and leaves rail and itinerary support intact.

Reviewed all 759 city entries against the [OurAirports CSV](https://ourairports.com/data/airports.csv) using municipality, airport name, administrative region and position. The 281 nonempty entries include aliases for the same catchment. Check new transport airports against the [CAAC 2025 report](https://www.caac.gov.cn/XXGK/XXGK/TJSJ/202602/t20260226_230119.html). The catalog includes XNT, LIJ, JRJ and BZJ even where the source scheduled-service flag lags. Codes alone never establish available routes.

Use BJS for PEK/PKX, SHA for SHA/PVG, CTU for CTU/TFU, SIA for XIY and TPE for TPE/TSA. Dalian uses DLC. Airport names containing a district or county require review. Do not infer a code by romanization alone (e.g. Jinzhou 晋州/锦州, Yichun 宜春/伊春, Yulin 玉林/榆林). Chongqing's center uses AreaCity record 50. Do not silently substitute nearby airports. County airfields without a corresponding city entry remain available as terminal coordinates only.

Run TestCatalogCoverage after updates. LIVE_JOURNEY_INTEGRATION=1 with LIVE_JOURNEY_MATRIX=1 exercises direct routes. LIVE_JOURNEY_TRANSFER=1 additionally checks Beijing via Changsha to Nanning with station lookup.
