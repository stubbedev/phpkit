<?php

namespace Uninitialized;

function created(): \DOMCharacterData
{
    new \Generator();
    new \WeakReference();
    try {
        new \Directory();
    } catch (\Error) {
    }
    $node = new \DOMNode();
    $statement = new \PDOStatement();
    echo $node::class, $statement::class;

    return new \DOMCharacterData();
}

function written(\XMLWriter $writer, \ZipArchive $archive): void
{
    $writer->text('text');
    $writer->openMemory();
    $archive->close();
    try {
        $writer->text('text');
        $archive->close();
    } catch (\Error) {
    }
}

/** @param array<string, int|list<string>> $nested */
function walked(array $nested, float $any): string
{
    array_walk_recursive($nested, 'strlen');
    array_walk_recursive($nested, function (int|string $leaf, int|string $key): void {
        echo $leaf, $key;
    });
    if (is_nan($any)) {
        return '';
    }

    return (string) $any;
}

function text(float $any, float $finite): string
{
    if (is_finite($finite)) {
        return $finite . "$any";
    }

    return strval($any);
}

function inert(): void
{
    new \Exception('a');
    new \SplObjectStorage();
}
