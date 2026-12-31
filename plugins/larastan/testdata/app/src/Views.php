<?php

namespace App;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection;

final class Views
{
    /** @param view-string $view */
    public function show(string $view): string
    {
        return $view;
    }

    /**
     * @param model-property<User> $column
     * @param array<model-property<User>, view-string|null> $all
     * @param collection-of<User> $users
     * @param collection-of<string, User> $keyed
     * @param builder-of<User> $query
     * @return view-string
     */
    public function made(string $column, array $all, Collection $users, Collection $keyed, Builder $query): string
    {
        $this->show('home');
        $this->show($column);
        $this->show($all[$column] ?? 'none');
        $this->show(5);
        $query->sole()->missing();
        foreach ($users->all() as $user) {
            $user->missing();
        }
        foreach ($keyed->all() as $key => $user) {
            $this->show($key);
            $user->missing();
        }

        return 'home.index';
    }

    /**
     * @phpstan-type view-string int
     * @param unknown-string $other
     */
    public function other(string $other): void
    {
    }
}
