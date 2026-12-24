<?php

namespace App\CallableThrows;

final class Reader
{
    /** @throws \RuntimeException */
    public static function open(string $path): string
    {
        throw new \RuntimeException($path);
    }

    /** @throws \RuntimeException */
    public function read(string $path): string
    {
        throw new \RuntimeException($path);
    }
}

/** @throws \RuntimeException */
function load(string $path): string
{
    throw new \RuntimeException($path);
}

/** @return list<\Closure> */
function created(Reader $reader): array
{
    return [load(...), Reader::open(...), $reader->read(...)];
}

function guarded(): ?\Closure
{
    try {
        return load(...);
    } catch (\RuntimeException) {
        return null;
    }
}

function called(Reader $reader): string
{
    return load('a') . Reader::open('a') . $reader->read('a');
}
