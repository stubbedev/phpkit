<?php

namespace App\DocumentedLambdas;

/** @final */
class Handlers
{
    public const KIND = 'handler';

    /** @var array<int, string> */
    private array $names = [];

    /** @return array<string, \Closure> */
    public function handlers(): array
    {
        /** @param string[] $errors */
        $first = static function (array $errors, int $level): void {
            foreach ($errors as $error) {
                echo strlen($error), abs($error), $level;
            }
        };
        $handlers = ['first' => $first];
        /** @param array<string, int> $sizes */
        $handlers['second'] = static fn (array $sizes): string => implode(',', array_map(strlen(...), $sizes));
        $handlers['third'] = static function (array $errors): void {
            foreach ($errors as $error) {
                echo strlen($error);
            }
        };

        return $handlers;
    }

    public function name(array $names): string
    {
        foreach ($names as $id => $_) {
            $this->names[$id] = 'a';
        }

        return implode(',', $this->names);
    }
}
