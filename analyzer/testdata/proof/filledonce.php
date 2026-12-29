<?php
namespace FilledOnce;
class Constant {
    public readonly int $n;
    private readonly ?string $name;
    private readonly string $late;
    public function __construct() {
        $this->n ??= 1;
        $this->n ??= 2;
        $this->name ??= 'a';
    }
    public function late(): string { return $this->late ??= 'x'; }
    public function again(): void { $this->name ??= 'b'; }
    public function __clone() { $this->n ??= 4; }
}
class Told {
    public readonly ?int $n;
    public function __construct(?int $n) {
        $this->n = $n;
        $this->n ??= 2;
    }
}
class Space {
    private readonly string $root;
    private readonly array $made;
    public function __construct() { $this->root ??= 'a'; }
    public function make(): void { $this->made ??= []; }
}
class Pool extends Space { public function init(): void { parent::__construct(); } }
class Given {
    private readonly string $root;
    public function __construct(string $root) { $this->root = $root; }
    private function fill(): void { $this->root ??= 'a'; }
    public function root(): string { $this->fill(); return $this->root; }
}
class Both extends Given { public function init(): void { parent::__construct('b'); } }
class Looped {
    private readonly int $n;
    /** @param list<int> $all */
    public function __construct(array $all) {
        foreach ($all as $one) { $this->n ??= $one; }
        $this->n ??= 0;
    }
    public function n(): int { return $this->n; }
    public function named(string $name): void { $this->{$name} ??= 1; }
}
foreach ([
    'constant' => fn() => (clone new Constant())->late(),
    'null' => fn() => (new Constant())->again(),
    'told' => fn() => new Told(null),
    'told 1' => fn() => new Told(1),
    'pool' => function () { $p = new Pool(); $p->init(); $p->init(); $p->make(); $p->make(); },
    'both' => function () { $b = new Both('a'); $b->init(); },
    'looped' => fn() => (new Looped([3, 4]))->n(),
] as $what => $run) {
    try { $run(); echo "$what\n"; } catch (\Error $e) { echo $what, ': ', $e->getMessage(), "\n"; }
}
