# Glossary

This glossary explains configuration and counting terms used in ConfigTally documentation.

## Terms

**Configuration**
Settings that control how a program behaves, often stored in files, environment variables or command line options.

**Default**
The value used when no other value is supplied. Defaults should be safe and documented.

**Environment variable**
A named value provided by the process environment, often used for deployment specific settings and secrets references.

**JSON Pointer**
A string syntax for identifying a value inside a JSON document, such as `/server/port`. Each slash separates one reference token from the next.

**Key**
The name of a configuration entry. Keys should be stable because scripts and users may depend on them.

**Override**
A value that replaces a default or a lower priority value.

**Path**
A sequence that locates a nested value, for example the route from a root object to a field inside it.

**Policy**
A rule used to decide whether a configuration, count or result is acceptable.

**Precedence**
The order in which configuration sources win when they set the same key. A clear precedence rule prevents surprise values in production.

**Schema**
A description of the expected shape, types and constraints of configuration data.

**Tally**
A count of items that match a rule or category. A tally should state what was counted and what was excluded.

**Value**
The data assigned to a key, such as a string, number, boolean, list or object.

## Review notes

When documenting a new setting, state its key, type, default, allowed values and precedence. If a path uses JSON Pointer syntax, show one complete example.
