<?php

namespace {
    function counted(string $text): int|false|null {}
    function described(string $text): int|false|null {}
    function declaredhere(): array {}
    function overloaded($value): string|false {}
    function converted($value): object|int|float {}
    class Stubbed
    {
        public function size(): int|false {}
        public function length(): int|false {}
    }
}

namespace Named {
    class Node
    {
        public function next(): ?Node {}
    }
}
