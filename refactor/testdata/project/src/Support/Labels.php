<?php

declare(strict_types=1);

namespace App\Support;

use App\Models\User;

use function App\upper;

final class Labels
{
    public function of(User $user): string
    {
        $label = $user->label();

        return upper($label);
    }

    /**
     * @return array<string, User>
     */
    public function all(User ...$users): array
    {
        $all = [];
        foreach ($users as $user) {
            $all[$this->of($user)] = $user;
        }

        return $all;
    }
}
