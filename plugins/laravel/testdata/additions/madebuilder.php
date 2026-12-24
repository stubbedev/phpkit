<?php
namespace Added;

use App\Models\Scoped\Article;

function made(string $name): void
{
    Article::query()->macro($name, fn (): int => 1);
}
