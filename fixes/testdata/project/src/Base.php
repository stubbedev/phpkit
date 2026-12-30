<?php

declare(strict_types=1);

namespace App;

use App\Shapes\Kind;
use DateTimeInterface as Moment;

abstract class Base
{
    protected int $made = 0;

    public function __construct(protected ?Moment $at = null, int ...$sizes)
    {
        $this->made = count($sizes);
    }

    abstract protected function kindOf(Kind $kind): ?Kind;

    public function add(int &$by, string $text = 'a', Moment ...$others): static
    {
        $by += $this->made + strlen($text) + count($others);

        return $this;
    }

    public static function shared(): void {}

    final public function sealed(): void {}

    private function hidden(): int
    {
        return $this->made;
    }

    public function shown(): int
    {
        return $this->hidden();
    }

    protected function stops(): never
    {
        exit;
    }
}

abstract class Derived extends Base
{
    public function own(): void {}
}
