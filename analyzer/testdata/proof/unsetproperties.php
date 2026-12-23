<?php

declare(strict_types=1);

namespace App\Proof\Unsets;

final class Registry
{
    /** @var non-empty-array<string, int> */
    private array $filled = ['a' => 1];

    /** @var non-empty-array<string, int> */
    private static array $shared = ['a' => 1];

    /** @var list<int> */
    private array $listed = [1, 2];

    /** @var array{a: int, b?: int} */
    private array $shaped = ['a' => 1];

    /** @var array<string, non-empty-list<int>> */
    private array $nested = [];

    /** @var array<string, int> */
    private array $map = [];

    public function breaks(string $key, int $at): void
    {
        unset($this->filled[$key]);
        unset(self::$shared[$key]);
        unset($this->listed[$at]);
        unset($this->listed[$this->position()]);
        unset($this->shaped['a']);
        unset($this->nested[$key][$at]);
        unset($this->nested[$key][$this->position()]);
    }

    public function keeps(string $key, int $at): void
    {
        unset($this->shaped['b']);
        unset($this->nested[$key]);
        unset($this->map[$key]);
        unset($this->map[$this->name()]);
        $listed = $this->listed;
        unset($listed[$at]);
        $this->listed = array_values($listed);
    }

    private function position(): int
    {
        return random_int(0, 3);
    }

    private function name(): string
    {
        return 'a' . random_int(0, 3);
    }
}
