<?php

function matched(string $text): string
{
    return match (PHP_MINOR_VERSION) {
        0, 1 => utf8_encode($text),
        2, 3, 4 => $text,
        default => utf8_decode($text),
    };
}

function tested(string $text): string
{
    return match (true) {
        PHP_VERSION_ID < 80200 => utf8_encode($text),
        version_compare(PHP_VERSION, '8.4', '<') => utf8_encode($text),
        default => $text,
    };
}
