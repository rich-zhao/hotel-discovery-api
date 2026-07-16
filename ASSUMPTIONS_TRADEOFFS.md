# Assumptions & Tradeoffs

- I wasn't actually sure of whether I was supposed to keep it simple and pull the mock data in-memory to work on, or to have a separate database and use that data. So I implemented both ways and made we can use either one via dependency injection.
- The in-memory would only work for the take-home and the database version would be more realistic for prod, where we'd have much more data
- I didn't include pagination for this, but in a prod environment we would definitely want that
- I noticed at the last minute I used min_price and max_price instead of price_range -- assuming that is still okay. If we used price_range i would have to come up with a parsing logic and how to define price_range, so i opted for min_price and max_price.