<?php

namespace App\TypeAliases;

/**
 * @phpstan-type Loop int|Loop
 * @phpstan-type Itself Itself
 * @phpstan-type Ping Pong|int
 * @phpstan-type Pong Ping|string
 * @phpstan-type UsesLoop list<Loop>
 * @phpstan-type Tree array<string, Tree|int>
 * @phpstan-type Plain int|string
 * @phpstan-type Missing \App\TypeAliases\Nowhere
 */
final class Aliases
{
    use Linked;
}

/**
 * @phpstan-type Node array{next: Node|null}
 */
trait Linked
{
}
