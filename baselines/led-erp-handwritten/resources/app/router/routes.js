import Login from '../views/pages/Login.vue';
import Dashboard from '../views/pages/Dashboard.vue';
import PrivateLayout from '../views/layouts/PrivateLayout.vue';

import PartnerIndex from '../views/pages/private/partner/Index.vue';
import PartnerCreate from '../views/pages/private/partner/Create.vue';
import PartnerEdit from '../views/pages/private/partner/Edit.vue';

import LinkmanIndex from '../views/pages/private/linkman/Index.vue';
import LinkmanCreate from '../views/pages/private/linkman/Create.vue';
import LinkmanEdit from '../views/pages/private/linkman/Edit.vue';

import ProductCategoryIndex from '../views/pages/private/product-category/Index.vue';
import ProductCategoryCreate from '../views/pages/private/product-category/Create.vue';
import ProductCategoryEdit from '../views/pages/private/product-category/Edit.vue';

import ProductIndex from '../views/pages/private/product/Index.vue';
import ProductCreate from '../views/pages/private/product/Create.vue';
import ProductEdit from '../views/pages/private/product/Edit.vue';

import QuotationIndex from '../views/pages/private/quotation/Index.vue';
import QuotationCreate from '../views/pages/private/quotation/Create.vue';
import QuotationEdit from '../views/pages/private/quotation/Edit.vue';

import SalesOrderIndex from '../views/pages/private/sales-order/Index.vue';
import SalesOrderCreate from '../views/pages/private/sales-order/Create.vue';
import SalesOrderEdit from '../views/pages/private/sales-order/Edit.vue';

import DeliveryOrderIndex from '../views/pages/private/delivery-order/Index.vue';
import DeliveryOrderCreate from '../views/pages/private/delivery-order/Create.vue';
import DeliveryOrderEdit from '../views/pages/private/delivery-order/Edit.vue';

import ReceiptIndex from '../views/pages/private/receipt/Index.vue';
import ReceiptCreate from '../views/pages/private/receipt/Create.vue';
import ReceiptEdit from '../views/pages/private/receipt/Edit.vue';

import PartnerBalanceIndex from '../views/pages/private/partner-balance/Index.vue';
import PartnerBalanceCreate from '../views/pages/private/partner-balance/Create.vue';
import PartnerBalanceEdit from '../views/pages/private/partner-balance/Edit.vue';

/**
 * Track A route table (realsee private/{module}/{Index,Create,Edit} layout).
 *
 * Module pages live under the PrivateLayout parent (sidebar + top bar +
 * global alert). Every module registers the three page routes whose names
 * the generic components reference: {module}.index / {module}.create /
 * {module}.edit (Edit pages read the :id param from the route).
 *
 * Guards (router/index.js): requiresAuth on the private subtree; detail
 * pages additionally re-check record-level abilities from the show()
 * payload — the route only gates authentication, not per-ability access.
 */
export default [
    {
        path: '/login',
        name: 'login',
        component: Login,
        meta: { isPublicAuthPage: true },
    },
    {
        path: '/',
        component: PrivateLayout,
        meta: { requiresAuth: true },
        children: [
            {
                path: '',
                redirect: { name: 'dashboard' },
            },
            {
                path: 'dashboard',
                name: 'dashboard',
                component: Dashboard,
            },
            {
                path: 'partner',
                name: 'partner.index',
                component: PartnerIndex,
            },
            {
                path: 'partner/create',
                name: 'partner.create',
                component: PartnerCreate,
            },
            {
                path: 'partner/:id',
                name: 'partner.edit',
                component: PartnerEdit,
            },
            {
                path: 'linkman',
                name: 'linkman.index',
                component: LinkmanIndex,
            },
            {
                path: 'linkman/create',
                name: 'linkman.create',
                component: LinkmanCreate,
            },
            {
                path: 'linkman/:id',
                name: 'linkman.edit',
                component: LinkmanEdit,
            },
            {
                path: 'product-category',
                name: 'product-category.index',
                component: ProductCategoryIndex,
            },
            {
                path: 'product-category/create',
                name: 'product-category.create',
                component: ProductCategoryCreate,
            },
            {
                path: 'product-category/:id',
                name: 'product-category.edit',
                component: ProductCategoryEdit,
            },
            {
                path: 'product',
                name: 'product.index',
                component: ProductIndex,
            },
            {
                path: 'product/create',
                name: 'product.create',
                component: ProductCreate,
            },
            {
                path: 'product/:id',
                name: 'product.edit',
                component: ProductEdit,
            },
            {
                path: 'quotation',
                name: 'quotation.index',
                component: QuotationIndex,
            },
            {
                path: 'quotation/create',
                name: 'quotation.create',
                component: QuotationCreate,
            },
            {
                path: 'quotation/:id',
                name: 'quotation.edit',
                component: QuotationEdit,
            },
            {
                path: 'sales-order',
                name: 'sales-order.index',
                component: SalesOrderIndex,
            },
            {
                path: 'sales-order/create',
                name: 'sales-order.create',
                component: SalesOrderCreate,
            },
            {
                path: 'sales-order/:id',
                name: 'sales-order.edit',
                component: SalesOrderEdit,
            },
            {
                path: 'delivery-order',
                name: 'delivery-order.index',
                component: DeliveryOrderIndex,
            },
            {
                path: 'delivery-order/create',
                name: 'delivery-order.create',
                component: DeliveryOrderCreate,
            },
            {
                path: 'delivery-order/:id',
                name: 'delivery-order.edit',
                component: DeliveryOrderEdit,
            },
            {
                path: 'receipt',
                name: 'receipt.index',
                component: ReceiptIndex,
            },
            {
                path: 'receipt/create',
                name: 'receipt.create',
                component: ReceiptCreate,
            },
            {
                path: 'receipt/:id',
                name: 'receipt.edit',
                component: ReceiptEdit,
            },
            {
                path: 'partner-balance',
                name: 'partner-balance.index',
                component: PartnerBalanceIndex,
            },
            {
                path: 'partner-balance/create',
                name: 'partner-balance.create',
                component: PartnerBalanceCreate,
            },
            {
                path: 'partner-balance/:id',
                name: 'partner-balance.edit',
                component: PartnerBalanceEdit,
            },
        ],
    },
    {
        path: '/:pathMatch(.*)*',
        redirect: { name: 'dashboard' },
    },
];
