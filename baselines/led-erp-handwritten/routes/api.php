<?php

use App\Http\Controllers\LinkmanController;
use App\Http\Controllers\OrderLineController;
use App\Http\Controllers\PartnerController;
use App\Http\Controllers\ProductCategoryController;
use App\Http\Controllers\ProductController;
use App\Http\Controllers\QuotationController;
use App\Http\Controllers\QuotationLineController;
use App\Http\Controllers\DeliveryOrderController;
use App\Http\Controllers\DeliveryOrderLineController;
use App\Http\Controllers\PartnerBalanceController;
use App\Http\Controllers\ReceiptController;
use App\Http\Controllers\SalesOrderController;
use Illuminate\Support\Facades\Route;

/*
|--------------------------------------------------------------------------
| Track A API routes (realsee practice, M1-trimmed)
|--------------------------------------------------------------------------
| Same-origin SPA calls this file's endpoints with POST + `@`-prefixed JSON
| bodies (ModelList protocol); Sanctum resolves cookie sessions first, then
| Bearer tokens (shared acceptance runner). The current-user endpoint backs
| the frontend auth store.
*/

Route::get('/user', function () {
    return request()->user();
})->middleware('auth:sanctum');

// Authenticated module endpoints (cookie session for SPA, Bearer for tests).
Route::middleware('auth:sanctum')->group(function () {
    Route::apiResource('partners', PartnerController::class);
    Route::apiResource('linkmen', LinkmanController::class);
    Route::apiResource('product-categories', ProductCategoryController::class);
    Route::apiResource('products', ProductController::class);
    Route::apiResource('quotations', QuotationController::class);
    Route::apiResource('quotation-lines', QuotationLineController::class);
    Route::apiResource('sales-orders', SalesOrderController::class);
    Route::apiResource('order-lines', OrderLineController::class);

    // Lifecycle transitions（RB-01 / lifecycle）：POST /quotations/{id}/transitions/{action}
    Route::post('quotations/{quotation}/transitions/{action}', [QuotationController::class, 'transition'])
        ->name('quotations.transition');

    // Lifecycle transitions（三态）：POST /sales-orders/{id}/transitions/{approve|cancel}
    Route::post('sales-orders/{salesOrder}/transitions/{action}', [SalesOrderController::class, 'transition'])
        ->name('sales-orders.transition');
    Route::post('sales-orders/{salesOrder}/derive/{action}', [SalesOrderController::class, 'derive'])
        ->name('sales-orders.derive');

    Route::apiResource('delivery-orders', DeliveryOrderController::class);
    Route::apiResource('delivery-order-lines', DeliveryOrderLineController::class);
    Route::post('delivery-orders/{deliveryOrder}/transitions/{action}', [DeliveryOrderController::class, 'transition'])
        ->name('delivery-orders.transition');

    Route::apiResource('receipts', ReceiptController::class);
    Route::post('receipts/{receipt}/transitions/{action}', [ReceiptController::class, 'transition'])
        ->name('receipts.transition');

    Route::apiResource('partner-balances', PartnerBalanceController::class);
});
