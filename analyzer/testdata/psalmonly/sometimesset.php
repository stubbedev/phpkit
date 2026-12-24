<?php

namespace SometimesSet;

final class Branches
{
    private array $sometimes;
    private string $always;
    private string $chained;
    private string $listed;
    private string $listedOnce;
    private int $thrown;

    public function __construct(bool $flag, int $n)
    {
        if ($flag) {
            $this->sometimes = [];
        }
        $this->chained = $this->always = 'a';
        [$this->listed, $other] = $this->pair();
        if ($other === 'b') {
            [$this->listedOnce] = $this->pair();
        }
        if ($n > 3) {
            $this->thrown = 1;
        } else {
            throw new \LogicException();
        }
    }

    /** @return array{string, string} */
    private function pair(): array
    {
        return ['a', 'b'];
    }

    public function all(): array
    {
        return [$this->sometimes, $this->always, $this->chained, $this->listed, $this->listedOnce, $this->thrown];
    }
}

final class Helped
{
    private int $byHelper;
    private int $byBoth;

    public function __construct(bool $flag)
    {
        $this->help();
        if ($flag) {
            $this->byBoth = 1;
        }
    }

    private function help(): void
    {
        $this->byHelper = 1;
        $this->byBoth = 2;
    }
}

class Leaving
{
    protected string $left;

    public function __construct(bool $flag)
    {
        if ($flag) {
            return;
        }
        $this->left = 'a';
    }
}
