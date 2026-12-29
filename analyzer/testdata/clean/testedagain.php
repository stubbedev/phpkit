<?php

namespace TestedAgain;

class Route
{
    public function locksFor(): ?int
    {
        return is_dir(__DIR__) ? 5 : null;
    }

    public function parameter(string $name): string
    {
        return $name;
    }
}

class Request
{
    /** @var callable(): ?Route */
    private $resolver;

    /** @param callable(): ?Route $resolver */
    public function __construct(callable $resolver)
    {
        $this->resolver = $resolver;
    }

    /** @return ($name is null ? Route|null : string|null) */
    public function route(?string $name = null)
    {
        $route = ($this->resolver)();
        if ($route === null || $name === null) {
            return $route;
        }
        return $route->parameter($name);
    }
}

function testedWithAnd(Request $request): ?int
{
    if (!$request->route() instanceof Route) {
        return null;
    }
    $seconds = $request->route() && $request->route()->locksFor() ? $request->route()->locksFor() : 3;
    return $request->route()->locksFor() ?? $seconds;
}

function testedWithIf(Request $request): ?int
{
    if (!$request->route() instanceof Route) {
        return null;
    }
    if (!$request->route()) {
        echo "none\n";
    }
    return $request->route()->locksFor();
}

function testedWithMatch(Request $request): ?int
{
    if (!$request->route() instanceof Route) {
        return null;
    }
    $seconds = match (true) {
        $request->route() === null => 1,
        default => 2,
    };
    return $request->route()->locksFor() ?? $seconds;
}

function testedInLoop(Request $request): ?int
{
    if (!$request->route() instanceof Route) {
        return null;
    }
    for ($i = 0; $i < 2 && $request->route(); $i++) {
        echo $i, "\n";
    }
    return $request->route()->locksFor();
}

$request = new Request(static fn(): Route => new Route());
var_dump(testedWithAnd($request), testedWithIf($request), testedWithMatch($request), testedInLoop($request));
