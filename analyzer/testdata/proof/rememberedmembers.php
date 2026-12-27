<?php

namespace Proof\RememberedMembers;

final class Node
{
    public int $held = 0;
    public int $kept = 0;
}

final class Runs
{
    public function __construct(public ?\Closure $run = null)
    {
    }

    public function run(): void
    {
        if ($this->run !== null) {
            ($this->run)();
        }
    }
}

function written(Node $a, Node $b): void
{
    $one = $a->held === 1;
    $kept = $a->kept === 1;
    $b->held = 2;
    if ($one && $a->held === 1) {
        echo 'may be another object';
    }
    if ($kept && $a->kept === 1) {
        echo 'always';
    }
}

final class Edge
{
    public ?int $weight = 1;
    public ?int $length = 1;
}

function copied(Edge $a, Edge $b): int
{
    $weight = $a->weight;
    $b->weight = null;
    return $weight === null ? 0 : $a->weight;
}

function copiedOther(Edge $a, Edge $b): int
{
    $length = $a->length;
    $b->weight = null;
    return $length === null ? 0 : $a->length;
}

function called(Node $a, Runs $runs): void
{
    $one = $a->held === 1;
    $runs->run();
    if ($one && $a->held === 1) {
        echo 'may be written elsewhere';
    }
}

$node = new Node();
$node->held = 1;
$node->kept = 1;
written($node, $node);
$node->held = 1;
called($node, new Runs(function () use ($node): void {
    $node->held = 2;
}));
$edge = new Edge();
copiedOther($edge, $edge);
$edge->weight = 1;
try {
    copied($edge, $edge);
} catch (\TypeError) {
    echo 'returns null';
}
