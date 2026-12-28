// SPDX-License-Identifier: Elastic-2.0
import { productName } from '../../shared/product'

export default defineEventHandler((event) => languageStartPage(event, productName, '/'))
