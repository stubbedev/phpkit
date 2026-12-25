<?php

final class TestedArguments
{
    public ?int $held = null;

    /**
     * @param array{a?: string, b: string} $row
     *
     * @return list<mixed>
     */
    public function reported(object $any, array $row): array
    {
        return [
            json_decode($any->text) ?? [],
            json_decode($row['a']) ?? [],
            json_decode($missing) ?? [],
            json_decode($row['a'])['key'] ?? [],
            isset($row[strtolower($row['a'])]),
            empty(json_decode($any->flag)->name),
            array_key_first([$absent]) ?? [],
            (fn (): mixed => $unknown)() ?? [],
            $undefined::create() ?? [],
            $any->first->run() ?? [],
        ];
    }

    /**
     * @param array{a?: string, b: string, c?: array{d?: string}} $row
     *
     * @return list<mixed>
     */
    public function silent(object $any, array $row, ?self $other): array
    {
        return [
            $any->text ?? [],
            $any->inner->text ?? [],
            $row['a'] ?? [],
            $row['c']['d'] ?? [],
            isset($row['a'], $row['c']['d']),
            empty($any->flag->name),
            json_decode($any->text ?? '') ?? [],
            json_decode($row['a'] ?? $row['b']) ?? [],
            $other->held ?? 1,
        ];
    }
}
