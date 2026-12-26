<?php

namespace DomNullBytes;

function attribute(\Dom\HTMLDocument $d, string $s): \Dom\Attr { return $d->createAttribute($s); }
function ofClass(\Dom\XMLDocument $d, string $s): int { return $d->getElementsByClassName($s)->length; }
function named(\Dom\HTMLDocument $d, string $s): int { return $d->getElementsByTagName($s)->length; }
function inNamespace(\Dom\XMLDocument $d, string $s): int { return $d->getElementsByTagNameNS($s, 'a')->length; }
function relaxed(\Dom\XMLDocument $d, string $s): bool { return $d->relaxNgValidate($s); }
function validated(\Dom\XMLDocument $d, string $s): bool { return $d->schemaValidate($s); }
function savedHtml(\Dom\HTMLDocument $d, string $s): int|false { return $d->saveHtmlFile($s); }
function savedXhtml(\Dom\HTMLDocument $d, string $s): int|false { return $d->saveXmlFile($s); }
function savedXml(\Dom\XMLDocument $d, string $s): int|false { return $d->saveXmlFile($s); }

function known(\Dom\HTMLDocument $d): int { return $d->getElementsByTagName('p')->length; }
function checked(\Dom\HTMLDocument $d, string $s): int
{
    return str_contains($s, "\0") ? 0 : $d->getElementsByTagName($s)->length;
}
function caught(\Dom\HTMLDocument $d, string $s): int
{
    try {
        return $d->getElementsByTagName($s)->length;
    } catch (\ValueError) {
        return 0;
    }
}
function unaffected(\Dom\HTMLDocument $d, string $s): ?string { return $d->getElementById($s)?->id; }
