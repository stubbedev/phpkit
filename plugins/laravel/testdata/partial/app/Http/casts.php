<?php
namespace App\Http;

use App\Enums\Kind;
use App\Models\Metric;

function castsWithoutMigrations(Metric $metric): string
{
    $kind = $metric->kind;
    $value = $metric->kind->value;
    $seen = $metric->seen_at;
    $created = $metric->created_at;
    $labels = $metric->labels;
    $key = $metric->id;
    $unknown = $metric->unit;

    return match ($metric->kind) {
        Kind::Counter => 'c',
        Kind::Gauge => 'g',
        null => 'none',
    };
}

function castsAMethodMayReplace(\App\Models\Gauge $gauge): void
{
    $kind = $gauge->kind;
}
