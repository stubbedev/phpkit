<?php

namespace TextKeys;

/** @param array<string, int> $t */
function declared(array $t): void
{
    foreach ($t as $k => $v) {
        echo is_string($k) ? 'text' : 'int', "\n";
    }
}

function written(string $key): void
{
    $t = [];
    $t[$key] = 1;
    foreach ($t as $k => $v) {
        echo is_string($k) ? 'text' : 'int', "\n";
    }
    foreach (array_keys($t) as $k) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
    echo is_int(array_key_first($t)) ? 'int' : 'text', "\n";
    echo is_int(key($t)) ? 'int' : 'text', "\n";
}

function item(string $key): void
{
    $t = [$key => 1];
    foreach ($t as $k => $v) {
        echo $k === 42 ? 'int' : 'text', "\n";
    }
}

function flipped(string $key): void
{
    $t = array_flip([$key]);
    foreach ($t as $k => $v) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
    foreach (array_fill_keys([$key], 1) as $k => $v) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
    foreach (array_combine([$key], [1]) as $k => $v) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
    foreach (array_count_values([$key]) as $k => $v) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
    foreach (array_column([['id' => $key]], null, 'id') as $k => $v) {
        echo is_int($k) ? 'int' : 'text', "\n";
    }
}
