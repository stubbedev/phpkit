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
