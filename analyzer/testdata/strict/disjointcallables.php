<?php

namespace Strict\Disjointcallables;

class Chunk {}

class Page {}

interface Chunked
{
    /** @param callable(Chunk): bool $callback */
    public function each(callable $callback): void;

    /** @param callable(Chunk): bool $callback */
    public function wider(callable $callback): void;

    /** @return callable(): Chunk */
    public function maker(): callable;
}

class Chunks implements Chunked
{
    /** @param callable(Page): bool $callback */
    public function each(callable $callback): void {}

    /** @param callable(object): bool $callback */
    public function wider(callable $callback): void {}

    /** @return callable(): Page */
    public function maker(): callable { return fn (): Page => new Page(); }
}
