<?php

namespace Checks\SplLists;

/**
 * @param \SplStack<int> $stack
 * @param \SplHeap<int> $heap
 */
function typed(\SplStack $stack, \SplHeap $heap): int
{
    $stack->push('a');
    $heap->insert('a');

    return $stack->pop() + $heap->extract() + strlen($stack->top()) + strlen($heap->top());
}

function bare(\SplStack $stack, \SplHeap $heap, \SplMinHeap $min, \SplMaxHeap $max): void
{
    var_dump($stack, $heap, $min, $max);
}

/** @extends \SplMinHeap<int> */
class Ordered extends \SplMinHeap
{
    protected function compare(mixed $value1, mixed $value2): int
    {
        return strlen($value1);
    }
}

class Plain extends \SplStack
{
}
