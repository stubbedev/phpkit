<?php

namespace Undeclared\UntoldItems;

final class Tags
{
    private function parsed(string $doc): array
    {
        $tags = [];
        $name = '';
        foreach (explode("\n", $doc) as $line) {
            if ($line !== '') {
                $name = 'k' . $line;
            }
            if ($name !== '') {
                $tags[$name][] = $line;
            }
        }
        foreach (['var', 'return'] as $kind) {
            if (null === $first = $tags[$kind][0] ?? null) {
                continue;
            }
            $tags[$kind] = substr($first, 0, 2) ?: null;
        }

        return $tags;
    }

    private function grouped(string $doc): array
    {
        $groups = [];
        foreach (explode("\n", $doc) as $line) {
            $groups['k' . $line][] = $line;
        }

        return $groups;
    }

    /** @return array<string, int> */
    private function told(): array
    {
        return ['a' => 1];
    }

    /** @return array<mixed> */
    private function leftOpenOnPurpose(): array
    {
        return ['a' => 1];
    }

    private function nested(int $depth): array
    {
        return $depth === 0 ? [] : [$this->nested($depth - 1)];
    }

    private function unknown(): array
    {
        return json_decode('[]', true);
    }

    private function rows(string $text): array
    {
        return array_map(static fn (string $line): array => [$line, strlen($line)], explode(',', $text));
    }

    protected function overridden(): array
    {
        return ['a' => 1];
    }

    public function read(string $doc): array
    {
        $parsed = $this->parsed($doc);
        $first = $parsed['template'][0] ?? null;
        $groups = $this->grouped($doc);
        $joined = [...$groups['a'] ?? [], ...$groups['b'] ?? []];
        $told = $this->told();
        $open = $this->leftOpenOnPurpose();
        $nested = $this->nested(3);
        $unknown = $this->unknown();
        $rows = $this->rows($doc);
        $length = $rows[0][1] ?? 0;
        $overridden = $this->overridden();
        foreach ($rows as [$line, $size]) {
            $shown = $line . $size;
        }

        return [$first, $joined, $told, $open, $nested, $unknown, $length, $overridden];
    }
}
