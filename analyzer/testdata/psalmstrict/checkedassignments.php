<?php

namespace CheckedAssignments;

interface Source
{
    public function get(string $key): mixed;

    public function has(string $label): bool;
}

final class Reader
{
    private const OPTIONS = ['a' => 1];

    public function assignedInLoop(Source $source): string
    {
        $value = null;
        while ($source->has('a')) {
            $value = $source->get('a');
        }
        if (!is_string($value)) {
            throw new \Exception('x');
        }

        return $value;
    }

    public function assignedInLoopOnly(Source $source): string
    {
        foreach ([1, 2] as $_) {
            $value = $source->get('a');
        }
        if (!is_string($value)) {
            throw new \Exception('x');
        }

        return $value;
    }

    public function assignedBeforeLoop(array $items, Source $source): string
    {
        $value = $source->get('a');
        foreach ($items as $_) {
            echo 1;
        }
        if (!is_string($value)) {
            throw new \Exception('x');
        }

        return $value;
    }

    public function assignedInDoWhile(Source $source): string
    {
        $value = null;
        do {
            $value = $source->get('a');
        } while ($source->has('a'));
        if (!is_string($value)) {
            throw new \Exception('x');
        }

        return $value;
    }

    public function passedInCondition(Source $source): void
    {
        $label = $source->get('a');
        if ($label && $source->has($label)) {
            return;
        }
        echo gettype($label);
    }

    public function passedInLastAlternative(Source $source): void
    {
        $label = $source->get('a');
        if (!$label || !$source->has($label)) {
            return;
        }
        echo gettype($label);
    }

    public function assignedInLastAlternative(Source $source): void
    {
        $label = $source->get('a');
        if (!$label || !$length = strlen($label)) {
            return;
        }
        echo gettype($label), $length;
    }

    public function usedAsKey(Source $source): void
    {
        $option = $source->get('a');
        if (!isset(self::OPTIONS[$option])) {
            return;
        }
        echo gettype($option);
    }

    public function impliedByOther(Source $source): int
    {
        $group = $source->get('a');
        $kind = is_string($group) ? 1 : null;
        if ($kind === null) {
            throw new \Exception('x');
        }

        return $kind;
    }
}
