<?php

namespace App\Scopes;

use function App\sink;

$config = 'of the program';

function globals(): void
{
    global $config, $added;
    sink($config);
    $config = 'set by a function';
    $added = 'added by a function';
    sink($GLOBALS['config']);
    $GLOBALS['late'] = 'through the array';
}

function globalsRead(): void
{
    globals();
    sink($GLOBALS['late']);
    sink($GLOBALS['added']);
}

function named(string $name): void
{
    $plain = 'plain';
    $which = 'plain';
    sink($$which);
    $$name = 'by any name';
    sink($plain);
    extract(['extracted' => 'taken out', 'other' => 'other']);
    sink($extracted);
    sink(compact('plain')['plain']);
    sink(get_defined_vars()['which']);
}

function aliased(): void
{
    $value = 'before';
    $alias = &$value;
    $alias = 'through the alias';
    sink($value);
    $value = 'through the variable';
    sink($alias);
}

function included(): void
{
    $given = 'to the file';
    sink(include __DIR__ . '/included.php');
    sink($left);
}

function branches(bool $so, int $times): void
{
    $text = 'start';
    if ($so) {
        $text = 'replaced';
    } else {
        $text .= 'extended';
    }
    sink($text);
    for ($i = 0; $i < $times; $i++) {
        $text = $i > 1 ? $last : 'in the loop';
        $last = 'last time';
    }
    sink($text);
    sink(match (true) {
        $so => 'matched',
        default => $text ?: 'nothing',
    });
}

named('plain');
globalsRead();
sink($config);
included();
