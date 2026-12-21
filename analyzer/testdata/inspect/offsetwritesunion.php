<?php

namespace Inspect\OffsetWritesUnion;

/**
 * @param array{a: int}|false $shape
 * @param array{a: int}|null $nullable
 * @param list<int>|false $list
 */
function writes(string|false $text, string|int $either, \ArrayObject|false $object, array|false $shape, ?array $nullable, array|false $list): void
{
    $text[0] = 'x';
    $textAfter = $text;
    $either[0] = 'x';
    $eitherAfter = $either;
    $object['x'] = 1;
    $objectAfter = $object;
    $shape['x'] = 1;
    $shapeAfter = $shape;
    $nullable['x'] = 1;
    $nullableAfter = $nullable;
    $list[] = 1;
    $listAfter = $list;
}
