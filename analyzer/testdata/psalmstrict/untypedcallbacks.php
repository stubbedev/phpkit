<?php
namespace UntypedCallbacks;

class A
{
    /** @param mixed $m */
    public function one($m): array
    {
        return array_map(fn ($b): string => gettype($b), $m);
    }

    /** @param mixed $m */
    public function two($m): array
    {
        return array_filter($m, fn ($b): bool => gettype($b) === 'a');
    }

    /** @param mixed $m */
    public function three($m): array
    {
        return array_filter($m, fn ($b): bool => gettype($b) === 'a', ARRAY_FILTER_USE_KEY);
    }

    /** @param mixed $m */
    public function four($m): array
    {
        return array_map(fn ($b, $c): string => gettype($b) . gettype($c), $m, [1]);
    }

    /** @param mixed $m */
    public function five($m): array
    {
        return array_map(fn ($b, $c): string => gettype($b) . gettype($c), [1], $m);
    }

    /** @param array<string, mixed> $m */
    public function six(array $m): array
    {
        return array_map(fn ($b): string => gettype($b), $m['a'] ?? []);
    }

    public function seven(array $m): array
    {
        return array_map(fn ($b): string => gettype($b), $m);
    }

    public function eight(array $m): array
    {
        return array_filter($m, fn ($b): bool => gettype($b) === 'a');
    }

    public function nine(array $m): void
    {
        array_walk($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
    }

    public function ten(array $m): void
    {
        array_walk_recursive($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
    }

    /** @param array<string, int> $m */
    public function eleven(array $m): void
    {
        array_walk_recursive($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
    }

    /** @param mixed $m */
    public function twelve($m): void
    {
        array_walk($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
    }

    /** @param array<string, int> $m */
    public function thirteen(array $m): void
    {
        array_walk($m, function ($b, $k, $z): void { echo gettype($b) . gettype($k) . gettype($z); }, 3);
    }

    /** @param mixed $m */
    public function fourteen($m): void
    {
        usort($m, fn ($a, $b): int => gettype($a) <=> gettype($b));
        array_reduce($m, fn ($a, $b): int => 1, 1);
        uasort($m, fn ($a, $b): int => 1);
    }

    /** @param mixed $m */
    public function fifteen($m): bool
    {
        return array_any($m, fn ($a, $b): bool => gettype($a) === gettype($b)) || null !== array_find($m, fn ($a, $b): bool => gettype($a) === gettype($b));
    }

    /** @param list<int>|mixed $m */
    public function sixteen($m): array
    {
        return array_map(fn ($b): string => gettype($b), $m);
    }

    public function seventeen(): array
    {
        return array_map(fn ($b): string => gettype($b), []);
    }

    /** @param array<string, array<string, int>> $m */
    public function eighteen(array $m): void
    {
        array_walk_recursive($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
        array_walk_recursive($m, function (&$b, $k): void { $b = gettype($k); });
        array_walk($m, function (&$b, $k): void { $b = gettype($k); });
    }

    /** @param list<int> $m */
    public function nineteen(array $m): array
    {
        return array_map(fn ($b, $x = 1): string => gettype($b) . gettype($x), $m);
    }

    /** @param list<int> $m */
    public function twenty(array $m): array
    {
        return array_filter($m, fn ($b, $x = 1): bool => gettype($b) . gettype($x) === 'a');
    }

    /** @param list<int>|null $m */
    public function twentyone(?array $m): void
    {
        array_walk($m, function ($b, $k): void { echo gettype($b) . gettype($k); });
    }

    /** @param mixed $m */
    public function twentytwo($m): array
    {
        if (!is_array($m)) {
            return [];
        }

        return array_map(fn ($b): string => gettype($b), $m);
    }
}
