<?php

namespace Loose\Stringables;

/**
 * @param callable-object $callableObject
 * @param callable-array $callableArray
 * @param callable&\Countable $countable
 * @param callable&\Stringable $stringable
 */
function callableStrings(object $callableObject, array $callableArray, object $countable, object $stringable, object $object): void
{
    echo (string) $callableObject;
    echo (string) $callableArray;
    echo (string) $countable;
    echo (string) $stringable;
    echo $callableObject;
    echo $countable;
    echo "a{$callableObject}";
    echo "a{$countable}";
    echo 'a' . $callableObject;
    echo 'a' . $countable;
    echo 'a' . $stringable;
    echo 'a' . $object;
}
