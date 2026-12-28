<?php

namespace Undeclared\LastItemKept;

function goneOverTwice(int $number, string $text)
{
    $items = [$number, $text];
    foreach ($items as &$item) {
    }
    foreach ($items as $item) {
    }

    $last = $item;

    return [$last, $items];
}

function goneOverWithin(int $number, string $text)
{
    $items = [$number, $text];
    foreach ($items as $key => &$item) {
    }
    foreach ($items as $item) {
        foreach ($items as $other) {
        }
    }

    $last = $item;

    return [$last, $items, $other];
}

function letGoOf(int $number, string $text)
{
    $items = [$number, $text];
    foreach ($items as &$item) {
    }
    unset($item);
    foreach ($items as $item) {
    }

    $last = $item;

    return [$last, $items];
}
