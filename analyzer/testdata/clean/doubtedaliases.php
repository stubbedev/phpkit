<?php

declare(strict_types=1);

namespace DoubtedAliases;

class Node
{
    public static ?Node $last = null;
    public ?Node $next = null;
    public int|string $held = 0;

    public function change(): void
    {
        $this->held = 'changed';
    }

    public static function remember(Node $o): void
    {
        self::$last = $o;
        $o->held = 1;
        self::$last->held = 'new';
        show($o->held === 1);
    }
}

class Ring
{
    public Ring $next;
    public int|string $held = 0;

    public function __construct()
    {
        $this->next = $this;
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function copied(Node $o): void
{
    $a = ['x' => $o];
    $b = $a;
    $o->held = 1;
    $b['x']->held = 'new';
    show($o->held === 1);
}

/** @param list<Node> $nodes */
function visited(array $nodes, Node $o): void
{
    $o->held = 1;
    foreach ($nodes as $node) {
        $node->held = 'new';
    }
    show($o->held === 1);
}

/** @param list<Node> $nodes */
function named(array $nodes, Node $o, string $property): void
{
    $o->held = 1;
    foreach ($nodes as $node) {
        $node->{$property} = 'new';
    }
    show($o->held === 1);
}

function unpacked(Node $o): void
{
    $a = ['x' => $o];
    ['x' => $q] = $a;
    $o->held = 1;
    $q->held = 'new';
    show($o->held === 1);
}

/** @param list<array{Node, int}> $rows */
function unpackedRows(array $rows, Node $o): void
{
    $o->held = 1;
    foreach ($rows as [$node]) {
        $node->held = 'new';
    }
    show($o->held === 1);
}

function shifted(Node $o, Node $p): void
{
    $a = [$o, $p];
    $p->held = 1;
    array_shift($a);
    $a[0]->held = 'new';
    show($p->held === 1);
}

function spelled(Node $o): void
{
    $a = ['1' => $o];
    $o->held = 1;
    $a[1]->held = 'new';
    show($o->held === 1);
}

function called(Node $n, Node $o): void
{
    $n->next = $o;
    $n->change();
    $o->held = 1;
    if ($n->next !== null) {
        $n->next->held = 'new';
    }
    show($o->held === 1);
}

function many(Node $o, Node $q): void
{
    $x0 = new Node();
    $x0->next = $o;
    $x1 = new Node();
    $x1->next = $o;
    $x2 = new Node();
    $x2->next = $o;
    $x3 = new Node();
    $x3->next = $o;
    $x4 = new Node();
    $x4->next = $o;
    $x5 = new Node();
    $x5->next = $o;
    $x6 = new Node();
    $x6->next = $o;
    $x7 = new Node();
    $x7->next = $o;
    $x8 = new Node();
    $x8->next = $o;
    $x9 = new Node();
    $x9->next = $o;
    $x10 = new Node();
    $x10->next = $o;
    $x11 = new Node();
    $x11->next = $o;
    $x12 = new Node();
    $x12->next = $o;
    $x13 = new Node();
    $x13->next = $o;
    $x14 = new Node();
    $x14->next = $o;
    $x15 = new Node();
    $x15->next = $o;
    $x16 = new Node();
    $x16->next = $o;
    $x17 = new Node();
    $x17->next = $o;
    $x18 = new Node();
    $x18->next = $o;
    $x19 = new Node();
    $x19->next = $o;
    $x20 = new Node();
    $x20->next = $o;
    $x21 = new Node();
    $x21->next = $o;
    $x22 = new Node();
    $x22->next = $o;
    $x23 = new Node();
    $x23->next = $o;
    $x24 = new Node();
    $x24->next = $o;
    $x25 = new Node();
    $x25->next = $o;
    $x26 = new Node();
    $x26->next = $o;
    $x27 = new Node();
    $x27->next = $o;
    $x28 = new Node();
    $x28->next = $o;
    $x29 = new Node();
    $x29->next = $o;
    $x30 = new Node();
    $x30->next = $o;
    $x31 = new Node();
    $x31->next = $o;
    $x32 = new Node();
    $x32->next = $o;
    $z = new Node();
    $z->next = $q;
    $q->held = 1;
    $z->next->held = 'new';
    show($q->held === 1);
}

/** @param array<string, Node> $nodes */
function tested(array $nodes, Node $o): void
{
    if ($nodes['x']->held === 1) {
        $o->held = 'new';
        show($nodes['x']->held === 1);
    }
}

/** @param list<Node> $nodes */
function testedEach(array $nodes, Node $o): void
{
    foreach ($nodes as $node) {
        if ($node->held === 1) {
            $o->held = 'new';
            show($node->held === 1);
        }
    }
}

function round(Ring $n): void
{
    $n->next = $n;
    $n->next->next->held = 1;
    $n->held = 'new';
    show($n->next->next->held === 1);
}

function skipped(Ring $n, Ring $o, Ring $p): void
{
    $n->next = $o;
    $o->next = $p;
    $n->next = $n->next->next;
    $n->next->held = 1;
    $p->held = 'new';
    show($n->next->held === 1);
}

function skippedTo(Ring $n, Ring $o, Ring $p): void
{
    $n->next = $o;
    $o->next = $p;
    $n->next = $n->next->next;
    $p->held = 1;
    $n->next->held = 'new';
    show($p->held === 1);
}

function walked(Ring $n, Ring $o): void
{
    $n->next = $o;
    $n = $n->next;
    $n->held = 1;
    $o->held = 'new';
    show($n->held === 1);
}

$node = new Node();
Node::remember(new Node());
copied(new Node());
visited([$node], $node);
named([$node], $node, 'held');
unpacked(new Node());
unpackedRows([[$node, 1]], $node);
shifted(new Node(), new Node());
spelled(new Node());
called(new Node(), new Node());
many(new Node(), new Node());
$node->held = 1;
tested(['x' => $node], $node);
$node->held = 1;
testedEach([$node], $node);
round(new Ring());
skipped(new Ring(), new Ring(), new Ring());
skippedTo(new Ring(), new Ring(), new Ring());
walked(new Ring(), new Ring());
