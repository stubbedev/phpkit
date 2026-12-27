<?php

declare(strict_types=1);

namespace StoredAliases;

final class Node
{
    public ?Node $next = null;
    public int|string $held = 0;
    /** @var array<string, Node> */
    public array $items = [];
}

final class Copying
{
    public Node $node {
        set(Node $node) {
            $this->node = clone $node;
        }
    }
}

function show(string $form, bool $holds): void
{
    echo $form, $holds ? ' true' : ' false', "\n";
}

function itself(Node $n): void
{
    $n->next = $n;
    $m = $n;
    $n->next->held = 1;
    $m->held = 'new';
    show('never: itself, written by another name', $n->next->held === 1);
    $n->held = 1;
    $n->next->held = 'new';
    show('never: itself, written by the property', $n->held === 1);
}

function property(Node $n, Node $o): void
{
    $n->next = $o;
    $n->next->held = 1;
    $o->held = 'new';
    show('never: written by the variable', $n->next->held === 1);
    $o->held = 1;
    $n->next->held = 'new';
    show('never: written by the property', $o->held === 1);
}

function ring(Node $n, Node $o): void
{
    $n->next = $o;
    $o->next = $n;
    $n->held = 1;
    $n->next->next->held = 'new';
    show('never: written around the ring', $n->held === 1);
}

function item(Node $n, Node $o, Node $p): void
{
    $a = ['x' => $o, 'in' => ['y' => $p]];
    $o->held = 1;
    $a['x']->held = 'new';
    show('never: written by the item', $o->held === 1);
    $p->held = 1;
    $a['in']['y']->held = 'new';
    show('never: written by the nested item', $p->held === 1);
    $a['z'] = $n;
    $a['x']->held = 1;
    $o->held = 'new';
    show('never: after a write to another item', $a['x']->held === 1);
    $n->items['k'] = $o;
    $o->held = 1;
    $n->items['k']->held = 'new';
    show('never: written by the item of a property', $o->held === 1);
}

function replaced(Node $n, Node $o, Node $p): void
{
    $n->next = $o;
    $n->next = $p;
    $o->held = 1;
    $n->next->held = 'new';
    show('always: the property holds another', $o->held === 1);
    $n->next = clone $o;
    $n->next->held = 'new';
    show('always: the property holds a clone', $o->held === 1);
    $a = ['x' => $o];
    $a['x'] = $p;
    $a['x']->held = 'new';
    show('always: the item holds another', $o->held === 1);
    $a = ['x' => $o, 'x' => $p];
    $a['x']->held = 'new';
    show('unknown: the key is given twice', $o->held === 1);
}

function copied(Copying $c, Node $o): void
{
    $c->node = $o;
    $o->held = 1;
    $c->node->held = 'new';
    show('unknown: the hook stores a clone', $o->held === 1);
}

itself(new Node());
property(new Node(), new Node());
ring(new Node(), new Node());
item(new Node(), new Node(), new Node());
replaced(new Node(), new Node(), new Node());
copied(new Copying(), new Node());
