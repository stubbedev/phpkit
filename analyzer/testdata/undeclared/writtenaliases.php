<?php

namespace Undeclared\WrittenAliases;

function writtenByAnotherName(?string $name, bool $stop)
{
    $text = 'abc';
    $found = [];
    foreach ([1, 'x', null] as $item) {
        $item = &$text;
        if ($name !== null) {
            if ($stop) {
                break;
            }
        } elseif (is_null($text)) {
            $found = [1, 2, 3];
        }
    }
    $text = 1;
    if ($name !== null) {
        $name = '';
    }

    return [$found, $item, $name];
}

function writtenByALoop(int $count, bool $value, string $text)
{
    $fields = ['a' => 1, 'k' => 'v'];
    $kept = [$count, $text];
    foreach ([1, 'x', null] as $item) {
        $item = &$value;
        if ($count >= 2) {
            foreach ($fields as $value) {
                $text = $text . 'a';
            }
            $kept[] = $text;
        }
    }

    return [$value, $kept];
}
