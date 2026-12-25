<?php

namespace Agreed\Mixedarguments;

/** @template T */
interface Box
{
    /** @return T */
    public function get(): mixed;
}

class Item
{
}

/** @param Box<Item>|Box<mixed> $box */
function itemsFirst(Box $box): void
{
    \Agreed\shown($box);
    \Agreed\shown($box->get());
}

/** @param Box<mixed>|Box<Item> $box */
function mixedFirst(Box $box): void
{
    \Agreed\shown($box);
    \Agreed\shown($box->get());
}

/**
 * @param Box<Item> $items
 * @param Box<mixed> $any
 */
function joined(Box $items, Box $any, bool $first): void
{
    \Agreed\shown($first ? $items : $any);
    \Agreed\shown($first ? $any : $items);
    itemsFirst($any);
    mixedFirst($items);
}

/** @param Box<Item>|Box<\stdClass> $box */
function named(Box $box): void
{
    \Agreed\shown($box);
}
