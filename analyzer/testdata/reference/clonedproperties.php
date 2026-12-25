<?php

namespace ClonedProperties;

use function PHPStan\dumpType;

class Node
{
    public ?Node $next = null;
}

function tested(object $any, Node $node): void
{
    if (isset($any->attr)) {
        print_r((clone $any)->attr);
        $copy = clone $any;
        print_r($copy->attr);
        print_r($copy->other);
        print_r((clone $any)->other);
    }
    if (isset($node->attr)) {
        print_r((clone $node)->attr);
        $copy = clone $node;
        print_r($copy->attr);
    }
    if (property_exists($any, 'known')) {
        print_r((clone $any)->known);
    }
    print_r((clone $any)->attr);
}

function written(object $any, Node $node): void
{
    if (isset($any->attr)) {
        $any = $node;
        print_r((clone $any)->attr);
    }
    if (isset($node->attr)) {
        $copy = clone $node;
        $copy = new Node();
        print_r($copy->attr);
    }
    if (isset($node->attr)) {
        unset($node->attr);
        print_r((clone $node)->attr);
    }
}

function declared(Node $node): void
{
    if ($node->next !== null) {
        dumpType((clone $node)->next);
        $copy = clone $node;
        dumpType($copy->next);
    }
}
