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

function heldChild(\SimpleXMLElement $element): int
{
    $channel = $element->channel;

    return size($channel->item);
}

function tested(\SimpleXMLElement $element): int
{
    $channel = $element->channel;

    return isset($channel->item) ? size($channel->item) : 0;
}
