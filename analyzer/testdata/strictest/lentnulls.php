<?php

declare(strict_types=1);

namespace LentNulls;

function attributes(\SimpleXMLElement $element): int
{
    return count($element->attributes());
}

function children(\SimpleXMLElement $element): int
{
    return count($element->channel);
}

function grandchild(\SimpleXMLElement $element): ?string
{
    return $element->channel?->item?->getName();
}

function attributeName(\SimpleXMLElement $element): ?string
{
    return $element->attributes()?->getName();
}

/** @param array<int>|null $items */
function items(?array $items): int
{
    return count($items);
}
