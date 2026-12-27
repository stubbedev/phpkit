<?php

namespace Clean\ReplacedObjects;

final class Node
{
    public int $size = 1;
    public ?Node $next = null;
}

function replaced(Node $node, Node $other): bool
{
    $node->next = new Node();
    $size = &$node->next->size;
    $node->next = $other;
    $size = 7;

    return $node->next->size === 7;
}

function writtenAfterwards(Node $node, Node $other): bool
{
    $node->next = new Node();
    $size = &$node->next->size;
    $node->next = $other;
    $node->next->size = 9;

    return $size === 9;
}

function replacedItem(Node $other): bool
{
    $nodes = ['first' => new Node()];
    $size = &$nodes['first']->size;
    $nodes['first'] = $other;
    $size = 7;

    return $nodes['first']->size === 7;
}

function replacedArray(Node $other): bool
{
    $nodes = ['first' => new Node()];
    $size = &$nodes['first']->size;
    $nodes = ['first' => $other];
    $size = 7;

    return $nodes['first']->size === 7;
}

function destructured(Node $node, Node $other): bool
{
    $node->next = new Node();
    $size = &$node->next->size;
    [$node->next] = [$other];
    $size = 7;

    return $node->next->size === 7;
}

function replacedThroughAnotherName(Node $node, Node $other): bool
{
    $same = $node;
    $node->next = new Node();
    $size = &$node->next->size;
    $same->next = $other;
    $size = 7;

    return $node->next->size === 7;
}

function replacedOnOneBranch(Node $node, Node $other, bool $flag): bool
{
    $node->next = new Node();
    $size = &$node->next->size;
    if ($flag) {
        $node->next = $other;
    }
    $size = 7;

    return $node->next->size === 7;
}

final class Chain
{
    private ?Node $last = null;

    public function __construct(private Node $first)
    {
    }

    public function replacedByAMethod(): bool
    {
        $this->last = new Node();
        $size = &$this->last->size;
        $this->restart();
        $size = 7;

        return $this->last->size === 7;
    }

    private function restart(): void
    {
        $this->last = $this->first;
    }
}

final class Value
{
    public mixed $held = null;
    public ?Value $next = null;

    public function change(): void
    {
        $this->held = 'other';
    }
}

function same(Value $value): Value
{
    return $value;
}

function givenBack(Value $value): bool
{
    $value->next = new Value();
    $value->next->held = 1;
    $held = &$value->next->held;
    $same = $value->next;
    $value->next = $same;
    $value->next->held = 9;

    return $held === 1;
}

function givenBackByACall(Value $value): bool
{
    $value->next = new Value();
    $value->next->held = 1;
    $held = &$value->next->held;
    $value->next = same($value->next);
    $value->next->change();

    return $held === 1;
}

function givenBackToAnItem(Value $value): bool
{
    $values = ['first' => $value];
    $values['first']->held = 1;
    $held = &$values['first']->held;
    $values['first'] = $value;
    $values['first']->held = 9;

    return $held === 1;
}

function givenBackToAVariable(Value $value): bool
{
    $value->held = 1;
    $held = &$value->held;
    $same = $value;
    $value = $same;
    $value->held = 9;

    return $held === 1;
}

function givenBackToAVariableByACall(Value $value): bool
{
    $value->held = 1;
    $held = &$value->held;
    $value = same($value);
    $value->change();

    return $held === 1;
}

/** @param non-empty-list<Value> $values */
function givenBackByALoop(Value $value, array $values): bool
{
    $value->held = 1;
    $held = &$value->held;
    foreach ($values as $value) {
        $value->change();
    }

    return $held === 1;
}

function writtenByAnotherReference(Value $value): bool
{
    $value->held = 1;
    $held = &$value->held;
    $value = same($value);
    $other = &$value->held;
    $other = 9;

    return $held === 1;
}

function writtenAfterATest(Value $value): bool
{
    $value->held = 1;
    $held = &$value->held;
    $value = same($value);
    if (is_int($value->held)) {
        $value->change();
    }

    return $held === 1;
}

function writtenThroughAnotherName(Value $value): bool
{
    $value->held = 1;
    $held = &$value->held;
    $value = same($value);
    $other = $value;
    $other->held = 9;

    return $held === 1;
}
