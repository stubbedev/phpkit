<?php

namespace App\CreateElement;

function plain(\DOMDocument $document): ?\DOMElement
{
    try {
        return $document->createElement('item-list.entry_1');
    } catch (\DOMException $e) {
        return null;
    }
}

/** @param 'row'|'cell' $name */
function either(\DOMDocument $document, string $name): ?\DOMElement
{
    try {
        return $document->createElement($name);
    } catch (\DOMException $e) {
        return null;
    }
}

function invalid(\DOMDocument $document): ?\DOMElement
{
    try {
        return $document->createElement('1st');
    } catch (\DOMException $e) {
        return null;
    }
}

function dynamic(\DOMDocument $document, string $name): ?\DOMElement
{
    try {
        return $document->createElement($name);
    } catch (\DOMException $e) {
        return null;
    }
}
