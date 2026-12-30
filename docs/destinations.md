# The tools

What each tool is told, what it writes, what it asks of the page, and where each
fact comes from. A fact with no official page is not used here, and is listed as
not published.

For every tool:

- it loads only after the visitor accepts its category;
- it is never told an e-mail, a telephone, a CPF, a name or the content of a form;
- what it is told by the page's own words is in
  `assets/destinations/<key>.js`, and by the server's in `<key>.go`.

The third column says how the tool gets the address of the page. *Told*: the
package gives it the clean one. *Reads*: the tag reads it by itself, so it is not
loaded on a page whose address had to be cleaned.
