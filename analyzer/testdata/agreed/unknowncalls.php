<?php
namespace Agreed\Unknowncalls;
class A extends Missing {
    public ?int $declared = null;
    public readonly ?int $fixed;
    public static ?int $shared = null;
    public function __construct() { $this->fixed = rand() ?: null; }
    public function known(): int { return rand(); }
    public function get(): ?int { return $this->declared; }
    public function unknown(): void { if ($this->declared !== null) { $this->unk(); \Agreed\shown($this->declared); } }
    public function inherited(): void { if ($this->declared !== null) { $this->known(); \Agreed\shown($this->declared); } }
    public function readonly(): void { if ($this->fixed !== null) { $this->unk(); \Agreed\shown($this->fixed); } }
    public function statics(): void { if (self::$shared !== null) { $this->unk(); \Agreed\shown(self::$shared); } }
    public function result(): void { if ($this->get() !== null) { $this->unk(); \Agreed\shown($this->get()); } }
    public function guarded(): void { if ($this->declared !== null && method_exists($this, 'maybe')) { $this->maybe(); \Agreed\shown($this->declared); } }
    public function elsewhere(): void { if ($this->declared !== null) { unk(); \Agreed\shown($this->declared); } }
    public function twice(): void { $this->dynamic = 1; $this->dynamic = 2; }
    public function afterKnown(): void { $this->dynamic = 1; $this->known(); $this->dynamic = 2; }
    public function afterUnknown(): void { $this->dynamic = 1; $this->unk(); $this->dynamic = 2; }
    public function readAfterUnknown(): void { $this->dynamic = 1; $this->unk(); echo $this->dynamic; }
    public function checked(): void { if (isset($this->dynamic)) { $this->known(); $this->dynamic = 3; } }
    public function checkedBefore(): void { if (isset($this->dynamic)) { $this->unk(); $this->dynamic = 3; } }
    public function filled(): void { if (empty($this->dynamic)) { return; } if ($this->unk()) { echo 1; } else { echo 2; } echo $this->dynamic; }
    public function existing(): void { if (!property_exists($this, 'dynamic')) { return; } $this->unk(); echo $this->dynamic; }
    public function value(): void { if (isset($this->dynamic) && $this->dynamic === 1) { $this->unk(); \Agreed\shown($this->dynamic); } }
    public function empty(): void { if ($this->dynamic) { return; } $this->unk(); $this->dynamic = 6; }
}
class B extends Missing {
    private ?int $own = null;
    private function set(): void { $this->own = 1; }
    public function sets(): void { $this->set(); }
    public function unknown(): int { if ($this->own !== null) { $this->unk(); return $this->own; } return 0; }
}
