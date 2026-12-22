<?php

namespace Inspect\BuiltinMethods;

/** @param \ArrayIterator<int, string> $names */
function results(\ArrayIterator $names, \Collator $collator, \DateTimeImmutable $at, \NumberFormatter $format): void
{
    $name = $names->current();
    $key = $names->key();
    $count = $names->count();
    $locale = $collator->getLocale(0);
    $error = xml_error_string(3);
    $time = $at->getTimestamp();
    $empty = new \ArrayIterator([]);
    $none = $empty->current();
    $offset = 5;
    $number = $format->parse('12', 1, $offset);
    $items = [3 => 0, 'k' => ''];
    $collator->sort($items);
    $current = $offset;
    $first = $items;
}
