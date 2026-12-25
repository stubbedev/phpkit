<?php

namespace AssignedFallbacks;

/** @param null $given */
function show(mixed $given): void
{
}

final class Node
{
    public ?int $value = null;

    public ?Node $next = null;
}

function variable(?int $a): void
{
    show($a ?? ($a = 3));
    show($a);
}

function throughCall(?int $a): void
{
    show($a ?? strlen('x' . ($a = 3)));
    show($a);
}

function another(?int $a, ?string $b): void
{
    show($a ?? ($b = 'x'));
    show($a);
    show($b);
}

function chained(?int $a, ?int $b): void
{
    show($a ?? $b ?? ($a = 3));
    show($a);
    show($b);
}

function emptied(?int $a): void
{
    show($a ?? [$a = 3, $a = null]);
    show($a);
}

function property(Node $node): void
{
    show($node->value ?? ($node->value = 3));
    show($node->value);
}

function nested(Node $node): void
{
    show($node->next?->value ?? ($node->next = new Node())->value);
    show($node->next);
}

/** @param array<string, string> $items */
function offset(array $items): void
{
    show($items['k'] ?? ($items['k'] = 'v'));
    show($items['k']);
    show($items);
}

function undefined(bool $defined): void
{
    if ($defined) {
        $a = 5;
    }
    show($a ?? ($a = 'k'));
    show($a);
}

function short(?int $a): void
{
    show($a ?: ($a = 3));
    show($a);
}

function ternary(?int $a): void
{
    show($a !== null ? $a : ($a = 3));
    show($a);
}

function disjunction(?int $a): void
{
    if ($a !== null || ($a = 3)) {
        show($a);
    }
    show($a);
}
