<?php

namespace MatchedAgain;

final class Range
{
    public ?\DateTimeImmutable $least = null;

    /** @phpstan-impure */
    private function compare(\DateTimeImmutable $x, \DateTimeImmutable $y): int
    {
        $this->least = null;

        return $x <=> $y;
    }

    /** PHP throws the TypeError: compare() takes the date away that the arm gives. */
    public function clamp(\DateTimeImmutable $date): \DateTimeImmutable
    {
        return match (true) {
            $this->least !== null && $this->compare($date, $this->least) < 0 => $this->least,
            default => $date,
        };
    }
}
