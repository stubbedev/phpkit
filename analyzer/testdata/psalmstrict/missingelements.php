<?php

declare(strict_types=1);

namespace MissingElements;

function size(\SimpleXMLElement $element): int
{
    return count($element);
}

function grandchild(\SimpleXMLElement $element): int
{
    return size($element->channel->item);
}

function named(\SimpleXMLElement $element): string
{
    return $element->channel->item->getName();
}

function titles(\SimpleXMLElement $element): int
{
    $titles = 0;
    foreach ($element->channel->item as $item) {
        $titles += size($item->title);
    }

    return $titles;
}

function child(\SimpleXMLElement $element): int
{
    return size($element->channel);
}

function nested(\SimpleXMLElement $element): int
{
    $items = 0;
    foreach ($element->channel as $channel) {
        $items += size($channel->item);
    }

    return $items;
}

function tested(\SimpleXMLElement $element): int
{
    return isset($element->channel->item) ? size($element->channel->item) : 0;
}

function lent(\SimpleXMLElement $element): ?string
{
    return $element->channel?->item?->getName();
}

function text(\SimpleXMLElement $element): string
{
    return (string) $element->channel->item;
}

function listed(\SimpleXMLElement $element): int
{
    $children = $element->children('urn:a');
    $items = 0;
    foreach ($children->item as $item) {
        $items += size($item);
    }

    return $items + size($children->title);
}

function written(\SimpleXMLElement $element): void
{
    $element->channel->item->title = 'a';
    $element->channel->item['id'] = 'b';
    $element->channel->item->link['href'] = 'c';
    $element->channel->item->title .= 'd';
    unset($element->channel->item->link);
}
