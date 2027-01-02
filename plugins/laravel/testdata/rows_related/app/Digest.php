<?php

namespace App;

final class Digest
{
    public function register(): void
    {
        File::resolveRelationUsing('owner', static function (File $file) {
            $file->client_id = [];

            return $file->belongsTo(File::class);
        });
    }

    public function related(): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('id') as $byColumn) {
        }
        foreach ($rows->groupBy('client_id') as $pastColumn) {
        }
        foreach ($rows->keyBy('owner') as $byRelation) {
        }
        foreach ($rows->groupBy('client_id') as $pastRelation) {
        }
    }
}
