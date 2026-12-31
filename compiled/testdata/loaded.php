<?php
function loaded(string $kind, int $count): string
{
    $count = match (
        $kind
    ) {
        Kinds::FIRST => 1,
        Kinds::SECOND,
        Kinds::THIRD => 2,
        default => 3,
    };
    $named = match ($count) {
        Kinds::ONE => 'one',
        Kinds::TWO => 'two',
    };
    switch ($kind) {
        case Kinds::FIRST:
        case Kinds::SECOND:
            return $named;
        case Kinds::THIRD:
            return 'third';
    }
    do {
        $count--;
        if ($count === 2) {
            continue;
        }
    } while (
        $count > 0
    );
    return match ($kind) { Kinds::FIRST => 'a', default => 'b' } . match ($kind) { Kinds::FIRST => 'c', default => 'd' };
}
