<?php

namespace CreatedElements;

function known(\DOMDocument|\Dom\XMLDocument $d): void
{
    $row = $d->createElement('tr');
    $row->setAttribute('class', 'a');
    $d->createElement('xs:row')->setAttribute('class', 'a');
    foreach (['td', 'th'] as $name) {
        echo $d->createElement($name)->tagName;
    }
}

function given(\DOMDocument|\Dom\XMLDocument $d, string $name): void
{
    $d->createElement($name)->setAttribute('class', 'a');
}

function invalid(\DOMDocument|\Dom\XMLDocument $d): void
{
    $d->createElement('1 a')->setAttribute('class', 'a');
}

function checked(\DOMDocument|\Dom\XMLDocument $d, string $name): void
{
    $row = $d->createElement($name);
    if ($row !== false) {
        $row->setAttribute('class', 'a');
    }
}
