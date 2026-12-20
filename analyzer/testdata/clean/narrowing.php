<?php

namespace Narrowing;

final class Registry
{
    /** @var array<string, \stdClass> */
    private array $items = [];

    /** @var array<array<string, mixed>> */
    private array $overrides = [];

    public function first(): ?\stdClass
    {
        return $this->items ? reset($this->items) : null;
    }

    /**
     * @return array<string, mixed>
     */
    public function lastOverride(): array
    {
        return count($this->overrides) ? array_last($this->overrides) : [];
    }
}

/**
 * @return list<int>
 */
function bounds(int $to): array
{
    $output = [];
    for ($lower = 0; $lower < $to; $lower++) {
        $output[] = [$lower, $lower + 1];
    }
    $widths = [];
    if ($output !== [] && end($output)[1] < $to) {
        $widths[] = end($output)[0];
    }
    return $widths;
}

function path(string $uri): string
{
    $components = parse_url($uri);
    if ($components === false) {
        return '';
    }
    if ('' === $path = $components['path'] ?? '') {
        $components['path'] = '/';
    }
    return $components['path'];
}

function patched(string $code, int $at): string
{
    $code[$at] = '%';
    return $code;
}

/**
 * @param array<mixed> $widths
 * @return list<mixed>
 */
function appended(array $widths): array
{
    $list = [];
    foreach ($widths as $width) {
        $list[] = $width;
    }
    return $list;
}

function lastLine(string $text): string
{
    $lines = explode("\n", $text);
    return end($lines) . array_shift($lines);
}

/**
 * @param array<int, string> $map
 */
function takesMap(array $map): void
{
}

/**
 * @param array{radius?: int, omission?: string} $options
 */
function takesOptions(array $options): void
{
}

function plainArrays(array $values): void
{
    takesMap($values);
    takesOptions($values);
}
