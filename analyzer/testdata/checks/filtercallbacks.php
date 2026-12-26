<?php

namespace App\FilterCallbacks;

class Loud
{
    public function say(string $text): string
    {
        echo $text;

        return $text;
    }
}

/**
 * @param array{options: callable(string): string} $options
 * @param array<string, mixed> $definition
 * @param array<string, string> $texts
 */
function effectful(string $text, int $filter, bool $either, callable $callback, array $options, array $definition, array $texts): void
{
    filter_var($text, FILTER_CALLBACK, ['options' => 'var_dump']);
    filter_var($text, FILTER_CALLBACK, ['options' => [new Loud(), 'say']]);
    filter_var($text, FILTER_CALLBACK, ['options' => $callback]);
    filter_var($text, FILTER_CALLBACK, $options);
    filter_var($text, $filter, $definition);
    filter_var($text, $either ? FILTER_CALLBACK : FILTER_VALIDATE_INT, ['options' => 'var_dump']);
    filter_var(options: ['options' => 'var_dump'], filter: FILTER_CALLBACK, value: $text);
    filter_input(INPUT_GET, 'a', FILTER_CALLBACK, ['options' => 'var_dump']);
    filter_var_array($texts, ['a' => ['filter' => FILTER_CALLBACK, 'options' => 'var_dump']]);
    filter_var_array($texts, $definition);
}

/** @param array<string, string> $texts */
function effectless(string $text, bool $either, array $texts): void
{
    filter_var($text);
    filter_var($text, FILTER_VALIDATE_INT);
    filter_var($text, FILTER_VALIDATE_REGEXP, ['options' => ['regexp' => '/a/']]);
    filter_var($text, FILTER_CALLBACK, ['options' => 'trim']);
    filter_var($text, options: ['options' => 'var_dump']);
    filter_var($text, $either ? FILTER_CALLBACK : FILTER_VALIDATE_INT, ['options' => $either ? 'trim' : 'strtolower']);
    filter_var_array($texts, ['a' => FILTER_VALIDATE_INT, 'b' => ['filter' => FILTER_CALLBACK, 'options' => 'trim']]);
}
