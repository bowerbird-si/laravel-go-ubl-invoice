# Security

What the package refuses when it reads a document, what it checks when it writes one, and what your application must still do.

## Reading a document

- **No DTD and no external entity:** every `<!DOCTYPE …>` declaration is refused with `ErrUnsafeXML`. The reader fetches no file and no URL.
- **Entities:** only the five predefined entities and numeric character references are read. An unknown entity is `ErrMalformedXML`.
- **Well-formedness:** the declaration must come first, say XML 1.0 in UTF-8 and have the shape XML 1.0 gives it. Content outside the root, a second root, a prefix that is not declared, a prefix declared to no namespace (`xmlns:p=""`), a namespace name that is not a URI, the prefix `xmlns` in a name, a declaration that binds a reserved prefix, two attributes with one name in one namespace, an instruction whose target is `xml` in another case, an invalid character reference, a character XML 1.0 does not allow, `]]>` in character data, a `<` in an attribute value and two attributes without whitespace between them are refused. The reader checks this over the parser under it, which reads some of it and has the name tables of the Fourth Edition of XML 1.0: a name that starts with U+0387, with a character of the planes 1 to 14 or with U+F900 is refused here, where PHP's parser reads it. `security_test.go` has each case.
- **Limits:** `Limits` caps the input (10 MiB), the depth (64), the elements (100,000), the attributes on one element (64, namespace declarations counted) and the text (10 MiB, the name and the value of a namespace declaration counted as every attribute is). At most 256 namespace declarations are in scope at one time, whatever their number in the document: some libraries declare a namespace again on every element. Each is checked while the document is read, before the name of an element is looked up, not after.
- **Memory:** every element in one namespace shares the one name of its declaration; none holds a copy, so the memory grows with the document and not with the number of elements in a namespace. A document of 1 MB with 2,000 elements in one namespace of that size holds 6 MB; one of 10 MB with 100,000 elements holds 78 MB (measured with the garbage collector off, so that nothing is freed while it is read).
- **Time:** the time to read grows with the size of the document. `TestReadingTimeGrowsWithTheDocument` in `security_test.go` compares an invoice with ten times the lines. `TestReadingTimeGrowsWithDeclarations` does the same for a document whose elements carry the most namespace declarations the cap allows in scope, with every name looked up through all of them: ten times the elements take less than forty times as long. These comparisons take the shortest of three readings, with the garbage collected before each. Two namespaces are compared by what they are and never by the bytes of their names, however long a document makes them: `TestReadingTimeDoesNotDependOnTheLengthOfANamespaceName` reads 200 elements with 64 attributes in two namespaces of 4 MB in under a second over the declarations alone. `TestReadingTimeWhenAConstructNeverEnds` holds an absolute guard for a file of a million openings of a comment, of an instruction or of a CDATA section that nothing closes: each is refused in under ten seconds. The scan for a reference to a surrogate ends at the first of them, and the tokenizer refuses the document as unfinished.
- **Values:** a date, a time, a number or a boolean whose text is not of its XML Schema type is refused, for example `cbc:IssueDate is not a date`. PHP rolls such a date over to the next month and reads the start of such a number. `cbc:ChargeIndicator` is a boolean of XML Schema: `1` and `true` are a charge, and other text is refused. An allowance or charge without the indicator is refused too, as the schema requires it; PHP reads an allowance there, and from any text but `true`.
- **Attribute values:** a tab, a line feed or a carriage return written in an attribute value is a space, as XML says and as PHP's parser reads it; a reference to one of them is the character.
- **No document text in an error:** a parse error names the reason and the byte offset, or for a value that is not of its type the element, never the text of the document. A format verb prints `Decimal` for an amount. A log line with an error repeats nothing of the invoice.
- **Attachments:** the reader never takes a file path from a document. An embedded attachment stays as its base64 text until you call `DecodedBytes`.

## Writing a document

- **Escaping:** text and attribute values are escaped. A character XML 1.0 does not allow is refused instead of being written in a form no parser reads.
- **Names:** an attribute name must be an XML name without a prefix, and two attributes with one name are refused.
- **The schema:** the children of each element follow the UBL 2.1 schemas. A required element that is missing, an element the schema has no place for and an attribute the schema does not declare on the element are refused. Values are not checked: an amount may have more digits than the schema's type accepts. `xsd_order_test.go` checks the order of the elements of every write case against the schemas.
- **Files:** `Attachment.FilePath` is read only while file attachments are allowed: in the root package by default, as the PHP package does, with `ublinvoice.WithAllowFileAttachments(false)` off; in the Laravel adapter off by default, with `Config.AllowFileAttachments`. Never more than `MaxAttachmentBytes` (10 MiB).
- **No float:** no float reaches the output. `DecimalFromFloat` refuses `NaN` and the infinities.
- **No global state:** limits and the currency are options of each call or fields of a configuration. Two goroutines share no mutable state.

No file of the two packages that is not a test imports `unsafe`. The fuzz target `FuzzParse` reads arbitrary bytes, and its seeds are in `testdata/fuzz`.

## What your application must still do

- **Check the business rules and the arithmetic.** The package reads and writes UBL XML. Verify line totals and tax sums, look for duplicate invoice numbers, and run a validator for the rules of EN 16931 or of Peppol before you book an invoice or trigger a payment.
- **Keep attachments in memory.** Put the bytes into `Attachment.Base64Content`. If you turn file attachments on, give only paths from a list you control: a path that came from a request must not reach the generator.
- **Check external references.** `Attachment.ExternalReference` holds a URI from a document. Before you show it as a link or fetch it, check its scheme and host.
- **Set the limits for your endpoint.** Lower `Limits.MaxBytes` and `Limits.MaxTokenBytes` where no large attachment is expected. Reading a document of 10 MiB takes a noticeable fraction of a second; the limit is the guard.

## Reporting a vulnerability

Follow [SECURITY.md](../SECURITY.md). The threat model is in [design/threat-model.md](../design/threat-model.md).
