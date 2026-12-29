<?php
namespace RecordedMetrics;
use Relay\Table;
use Relay\TableMetricsSchemaException;
function correct(): void
{
    try {
        Table::recordMetrics('second', 1, 1, ['+hits' => 1]);
        Table::recordMetrics('minute', 60, 3600, ['+hits' => 1, '~time' => 2.5, '=last' => null]);
        Table::recordMetrics('most', 4294967295, 4294967295, ['+hits' => 1], null);
        Table::recordMetrics('named', 2, 4, ['+hits' => 1], null, 'app');
    } catch (TableMetricsSchemaException) {
    }
}
function uneven(): void { try { Table::recordMetrics('a', 3, 4, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function shorter(): void { try { Table::recordMetrics('b', 4, 2, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function never(): void { try { Table::recordMetrics('c', 2, 0, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function negative(): void { try { Table::recordMetrics('d', -2, -4, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function buckets(): void { try { Table::recordMetrics('e', 1, 4294967296, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function unmarked(): void { try { Table::recordMetrics('f', 2, 4, ['+hits' => 1, 'time' => 1]); } catch (TableMetricsSchemaException) { } }
function nameless(): void { try { Table::recordMetrics('g', 2, 4, ['+' => 1]); } catch (TableMetricsSchemaException) { } }
function twice(): void { try { Table::recordMetrics('h', 2, 4, ['+hits' => 1, '=hits' => 2]); } catch (TableMetricsSchemaException) { } }
function fieldless(): void { try { Table::recordMetrics('i', 2, 4, []); } catch (TableMetricsSchemaException) { } }
function text(): void { try { Table::recordMetrics('j', 2, 4, ['+hits' => '1']); } catch (TableMetricsSchemaException) { } }
function infinite(): void { try { Table::recordMetrics('k', 2, 4, ['~time' => \INF]); } catch (TableMetricsSchemaException) { } }
function early(): void { try { Table::recordMetrics('l', 2, 4, ['+hits' => 1], 0); Table::recordMetrics('l', 2, 4, ['+hits' => 1]); Table::recordMetrics('l', 2, 4, ['+hits' => 1], 0); } catch (TableMetricsSchemaException) { } }
function given(int $resolution, int $retention): void { try { Table::recordMetrics('m', $resolution, $retention, ['+hits' => 1]); } catch (TableMetricsSchemaException) { } }
function other(): void { Table::recordMetrics('minute', 60, 7200, ['+hits' => 1]); }
correct();
echo "correct passes\n";
foreach (['uneven', 'shorter', 'never', 'negative', 'buckets', 'unmarked', 'nameless', 'twice', 'fieldless', 'text', 'infinite', 'early', 'other'] as $refused) {
    try {
        (__NAMESPACE__ . '\\' . $refused)();
        echo "$refused passes\n";
    } catch (\Throwable $e) {
        echo $refused, ': ', $e::class, ': ', $e->getMessage(), "\n";
    }
}
