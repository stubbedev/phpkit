<?php

namespace UnknownClassOverlaps;

/** @param list<Missing\Node> $arguments */
function filtered(array $arguments): int
{
    $arrows = array_values(array_filter($arguments, static fn (Missing\Node $argument): bool => $argument instanceof Missing\Arrow));
    if ([] === $arrows) {
        return 1;
    }
    return 2;
}

function iterated(Missing\Node $node): void
{
    if ($node instanceof Missing\Returning) {
        foreach ($node as $child) {
            echo 1;
        }
    }
}

final class Known
{
}

function known(Known $known): void
{
    if ($known instanceof Missing\Returning) {
        foreach ($known as $child) {
            echo 1;
        }
    }
}
