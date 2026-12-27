<?php

namespace Agreed\JoinedSeparators;

final class Joined
{
    private function predicate(string $of): string
    {
        return $of;
    }

    /** @return non-empty-string */
    public function conditions(string $relation, ?string $name): string
    {
        $conditions = [];
        if ($name !== null) {
            $conditions[] = $this->predicate($relation);
        }
        $conditions[] = $this->predicate($relation);
        $conditions[] = $this->predicate($relation);
        return implode(' AND ', $conditions);
    }

    /** @return non-empty-string */
    public function three(string $file, int $line, string $message): string
    {
        return implode(':', [$file, $line, $message]);
    }

    /** @return non-empty-string */
    public function unseparated(string $one, string $two): string
    {
        return implode('', [$one, $two]);
    }
}
