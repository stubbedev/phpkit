<?php

abstract class PromotesRoutes
{
    protected Closure $late;

    /** @param list<string> $routes */
    public function __construct(protected array $routes, private string $tokens = '')
    {
        if ($this->tokens === '') {
            $this->settle();
        }
    }

    protected function settle(): void
    {
        $this->tokens = 'a';
    }
}

final class KeepsRoutesUnset extends PromotesRoutes
{
    public function __construct()
    {
        $this->late = static fn(): int => 1;
    }
}

final class PassesRoutes extends PromotesRoutes
{
    public function __construct()
    {
        parent::__construct([]);
        $this->late = static fn(): int => 1;
    }
}

final class HidesTokens extends PromotesRoutes
{
    private string $tokens;
    private int $settled;

    protected function settle(): void
    {
        $this->settled = 1;
    }
}

final class SetsInClosure
{
    public int $code;
    public int $given;

    public function __construct(Closure $by)
    {
        $this->given = 1;
        $by(function (): void {
            $this->code = 1;
        });
    }
}

final class FillsInLoop
{
    /** @var array<string, string> */
    private $filled;
    /** @var array<string, string> */
    private $started = [];

    public function __construct(string ...$given)
    {
        foreach ($given as $one) {
            $this->filled[$one] = $one;
            $this->started[$one] = $one;
        }
    }
}

final class OpensLazily
{
    private Closure $stream;

    public function __construct()
    {
        unset($this->stream);
    }
}

$anonymous = new class([]) extends PromotesRoutes {
    protected string $name;
};
