<?php
namespace Agreed\Taggedancestors;
class Node { public function id(): int { return 1; } }
/**
 * @property Node $client
 * @method list<string> tokens()
 */
interface Tagged { public function run(): int; }
class Impl implements Tagged {
    protected $client;
    public function __construct(Tagged $c) { $this->client = $c; }
    public function run(): int { \Agreed\shown($this->client); return 1; }
    /** @param array<string> $more */
    public function add(array $more): void { \Agreed\shown($this->tokens()); }
    public function tokens(): array { return ['a' => 'b']; }
    public function given(): Tagged { return $this->client; }
}
/** @property Node $client */
class Parented { }
class Child extends Parented {
    public $client;
    public function set(Tagged $c): void { $this->client = $c; \Agreed\shown($this->client); }
    public function read(): void { \Agreed\shown($this->client); }
}
class Declares {
    /** @var Node */
    protected $client;
    /** @return list<string> */
    public function tokens(): array { return []; }
}
class Overrides extends Declares {
    protected $client;
    public function __construct(Tagged $c) { $this->client = $c; }
    public function tokens(): array { \Agreed\shown($this->client); return ['a' => 'b']; }
}
/** @property Node $client */
class Describes extends Bare { public function read(): void { \Agreed\shown($this->client); } }
class Bare { public $client; }
