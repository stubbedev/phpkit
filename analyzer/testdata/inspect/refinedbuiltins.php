<?php

namespace RefinedBuiltins;

/** @param list<int> $list */
function refined(string $text, array $list): void
{
    $found = (int) @preg_match_all('/a/', $text);
    $size = sizeof($list);
    $token = strtok($text, ' ');
    $bytes = str_split($text, 2);
    $characters = mb_str_split($text);
}
