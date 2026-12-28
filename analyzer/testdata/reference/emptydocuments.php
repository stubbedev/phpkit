<?php

namespace Emptydocuments;

/** @param non-empty-string $file */
function loaded(\DOMDocument $d, string $text, string $file): void
{
    $d->load($text);
    $d->loadXML($text);
    $d->loadHTML($text);
    $d->loadHTMLFile($text);
    $d->loadXML('');
    $d->load($file);
    if ($text !== '') {
        $d->loadHTML($text);
    }
}
