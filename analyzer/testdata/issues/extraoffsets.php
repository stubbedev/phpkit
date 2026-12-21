<?php

namespace App\ExtraOffsets;

function first(\DOMElement $node, \SimpleXMLElement $xml, \PDORow $row): mixed
{
    $list = $node->getElementsByTagName('item');
    $attributes = $node->attributes;

    return [$list[0], $attributes['id'] ?? null, $xml['name'], $row['id'], $node[0]];
}
