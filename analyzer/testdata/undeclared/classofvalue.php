<?php

namespace Undeclared\ClassOfValue;

function classOf($value)
{
    try {
        $class = $value::class;
        $known = is_string($class);
        return $class;
    } catch (\TypeError) {
        return null;
    }
}

function classOfItem(array $values)
{
    foreach ($values as $value) {
        try {
            $class = $value::class;
            $short = strrchr($class, '\\');
        } catch (\TypeError) {
        }
    }
}

function classOfText(string $value)
{
    try {
        $class = $value::class;
    } catch (\TypeError) {
    }
}
