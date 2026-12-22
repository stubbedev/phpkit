<?php

declare(strict_types=1);

namespace App\MirroredSource;

final class Shown {}

function show(Shown ...$shown): void {}

function other(): void
{
    echo 1;
}

/** @param-out Node|null $node */
function replace(?Node &$node): void
{
    $node = null;
}

class Node
{
    public ?Node $next = null;
    public int $size = 1;
    public ?int $width = null;

    public function mutate(): void
    {
        $this->next = null;
    }

    public function next(): ?Node
    {
        return $this->next;
    }
}

class Tree
{
    public static ?Node $shared = null;
    public ?Node $head = null;
    public ?Node $tail = null;
    public ?int $count = null;
    public int|string|null $key = null;
    public ?bool $open = null;
    public mixed $any = null;
    public string $name = '';
    /** @var list<string> */
    public array $tags = [];
    /** @var array{a: Node|null, b?: int} */
    public array $shape = ['a' => null];

    public function property(): void
    {
        $h = $this->head;
        if ($h !== null) {
            show($this->head);
            echo $this->head->size;
        } else {
            show($this->head);
        }
        if ($h instanceof Node) {
            show($this->head);
        }
        if (is_object($h)) {
            show($this->head);
        }
        if (is_null($h)) {
            show($this->head);
        }
        if (isset($h)) {
            show($this->head);
        }
        if ($this->head !== null) {
            show($h);
        }
        show($this->head);
    }

    public function truthy(): void
    {
        $h = $this->head;
        if ($h) {
            show($this->head);
        }
        if (!$h) {
            show($this->head);
            return;
        }
        show($this->head);
    }

    public function shortCircuit(): void
    {
        $h = $this->head;
        $t = $this->tail;
        if ($h === null || $this->head->size > 1) {
            return;
        }
        show($this->head);
        if ($t !== null && $this->tail->size > 1) {
            show($this->tail);
        }
        echo $t !== null ? $this->tail->size : 0;
    }

    public function loops(): void
    {
        $h = $this->head;
        while ($h !== null) {
            show($this->head);
            $h = $h->next;
        }
        show($this->head);
    }

    public function chained(): void
    {
        $i = $j = $this->tail;
        if ($i !== null) {
            show($this->tail);
            show($j);
        }
        if ($j !== null) {
            show($this->tail);
        }
    }

    public function inCondition(int $limit, int $given): void
    {
        if (($h = $this->head) !== null) {
            show($this->head);
        }
        if ($t = $this->tail) {
            show($this->tail);
        }
        if (($n = $given) > 0) {
            show($given);
        }
        while (($h = $this->head) !== null) {
            show($this->head);
            other();
        }
    }

    public function scalars(): void
    {
        $count = $this->count;
        if ($count) {
            show($this->count);
        }
        if ($count === 0) {
            show($this->count);
        }
        if ($count !== 0) {
            show($this->count);
        }
        if ($count > 3) {
            show($this->count);
        }
        $key = $this->key;
        if (is_int($key)) {
            show($this->key);
        } else {
            show($this->key);
        }
        if (is_string($key)) {
            show($this->key);
        } else {
            show($this->key);
        }
        $open = $this->open;
        if ($open === false) {
            show($this->open);
        } else {
            show($this->open);
        }
        $any = $this->any;
        if (is_array($any)) {
            show($this->any);
        }
        $name = $this->name;
        if ($name !== '') {
            show($this->name);
        } else {
            show($this->name);
        }
        $tags = $this->tags;
        if (count($tags) > 0) {
            show($this->tags);
        }
        if ($tags === []) {
            show($this->tags);
        }
    }

    public function variables(?Node $x, int|string|null $key): void
    {
        $h = $x;
        if ($h !== null) {
            show($x);
        }
        if ($x !== null) {
            show($h);
        }
        $k = $h;
        if ($k !== null) {
            show($x);
            show($h);
        }
        $held = $key;
        if (is_int($held)) {
            show($key);
        }
        $reference = &$x;
        if ($reference !== null) {
            show($x);
        }
    }

    /** @param array<string, Node|null> $nodes */
    public function offsets(array $nodes, string $k): void
    {
        $h = $nodes[$k];
        if ($h !== null) {
            show($nodes[$k]);
            show($nodes);
        }
        $a = $this->shape['a'];
        if ($a !== null) {
            show($this->shape['a']);
        }
        $q = $nodes['q'];
        $nodes['p'] = null;
        if ($q !== null) {
            show($nodes['q']);
        }
        $nodes['q'] = null;
        if ($q !== null) {
            show($nodes['q']);
        }
    }

    public function notLinked(Node $node): void
    {
        $shared = self::$shared;
        if ($shared !== null) {
            show(self::$shared);
        }
        $next = $node->next();
        if ($next !== null) {
            show($node->next());
        }
        $node = $node->next;
        if ($node !== null) {
            show($node->next);
        }
    }

    public function ended(Node $node, ?Node $given): void
    {
        $h = $this->head;
        $h = $this->tail;
        if ($h !== null) {
            show($this->head);
            show($this->tail);
        }
        $this->tail = $given;
        if ($h !== null) {
            show($this->tail);
        }
        $n = $node->next;
        $node->mutate();
        if ($n !== null) {
            show($node->next);
        }
        $n = $node->next;
        replace($n);
        if ($n !== null) {
            show($node->next);
        }
        $n = $node->next;
        $node = new Node();
        if ($n !== null) {
            show($node->next);
        }
        $n = $node->next;
        $same = $node;
        $same->next = $given;
        if ($n !== null) {
            show($node->next);
        }
    }

    public function kept(Node $node, Node $elsewhere): void
    {
        $n = $node->next;
        other();
        $elsewhere->size = 3;
        if ($n !== null) {
            show($node->next);
        }
    }

    public function joined(bool $maybe): void
    {
        $h = $this->head;
        if ($maybe) {
            $h = null;
        }
        if ($h !== null) {
            show($this->head);
        } else {
            show($this->head);
        }
        $t = $this->tail;
        if ($t === null) {
            $t = new Node();
        }
        if ($t->size > 0) {
            show($this->tail);
        }
        $arm = $maybe ? $this->tail : null;
        if ($arm !== null) {
            show($this->tail);
        }
    }

    public function nullsafe(?Node $node): void
    {
        $width = $node?->width;
        if ($width !== null) {
            show($node);
            show($node->width);
        }
        if ($width) {
            show($node->width);
        }
        if ($width === null) {
            show($node);
        }
        $far = $node?->next?->width;
        if ($far !== null) {
            show($node->next);
        }
        $h = $this->head;
        $size = $h?->size;
        if ($size !== null) {
            show($this->head);
        }
    }

    /** @param array<string, Node|null> $nodes */
    public function coalesced(?Node $x, ?Node $y, array $nodes): void
    {
        $h = $x ?? null;
        if ($h !== null) {
            show($x);
        } else {
            show($x);
        }
        $h = $this->head ?? false;
        if ($h !== false) {
            show($this->head);
        } else {
            show($this->head);
        }
        $h = $nodes['a'] ?? null;
        if ($h !== null) {
            show($nodes['a']);
        } else {
            show($nodes['a'] ?? 1);
        }
        $h = $this->tail ?? $y;
        if ($h !== null) {
            show($this->tail);
        } else {
            show($this->tail);
        }
    }

    public function captured(?Node $x, Node $node): void
    {
        $h = $x;
        $n = $node->next;
        $f = static function () use ($h, $x, $n, $node): void {
            if ($h !== null) {
                show($x);
            }
            if ($n !== null) {
                show($node->next);
            }
        };
        $f();
    }

    /** @param array<string, mixed> $values */
    public function rewritten(array $values, bool $listed): string
    {
        $joined = '';
        $separated = $listed;
        foreach ($values as $key => $value) {
            if ($listed) {
                $label = $key;
                $nested = is_array($value);
            } else {
                $nested = false;
            }
            if ($nested) {
                $joined .= ':';
            } else {
                $value = is_scalar($value) ? (string) $value : '';
            }
            if ($listed) {
                if ($nested) {
                    $value = http_build_query([$label => $value]);
                } else {
                    $value = $label . $value;
                }
            }
            $joined .= $separated ? ',' . $value : $value;
        }
        return $joined;
    }
}
