<?php

namespace GroupedWrites;

/**
 * @param list<object> $jobs
 * @return list<int>
 */
function grouped(array $jobs, string $connection, string $queue): array
{
    $groups = [];
    foreach ($jobs as $job) {
        $groups[$connection . ':' . $queue]['connection'] = $connection;
        $groups[$connection . ':' . $queue]['queue'] = $queue;
        $groups[$connection . ':' . $queue]['jobs'][] = $job;
    }
    $sizes = [];
    foreach ($groups as $group) {
        $sizes[] = strlen($group['queue']) + count($group['jobs']);
    }
    return $sizes;
}
