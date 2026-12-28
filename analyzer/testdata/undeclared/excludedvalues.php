<?php

namespace Undeclared\ExcludedValues;

function wrapped($text)
{
    $value = unserialize($text);
    if ($value === 3 || $value === 'a') {
        throw new \InvalidArgumentException();
    }

    return [$value];
}

function unwrapped($text)
{
    $held = wrapped($text)[0];
    $whole = is_int($held);
    $isText = is_string($held);

    return [$whole, $isText];
}

unwrapped(serialize(2));
unwrapped(serialize('b'));
