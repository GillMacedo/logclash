# 0003: Model a store that types fields from the first value

**Decision:** a clash is a key path with more than one of string, number, bool and object. Arrays count as their elements, dots in keys nest, and integers and floats are both numbers.

**Why:** this is how Elasticsearch and OpenSearch dynamic mappings behave, and they are where these errors show up (`mapper_parsing_exception`, "can't merge a non object mapping"). Stores without fixed types won't reject these lines, but queries and dashboards over a key with two types still break.

**Cost:** an integer key that sometimes holds a float isn't reported, and string-to-number coercion in some stores means a few reported clashes index without errors.
