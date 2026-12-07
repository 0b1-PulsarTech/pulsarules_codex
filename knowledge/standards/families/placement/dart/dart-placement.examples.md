{{clauses "public-surface"}} - one barrel.

Bad:

```dart
import 'package:billing/src/invoice/invoice.dart';
```

Good:

```dart
library;

export 'src/invoice/invoice.dart' show Invoice;
export 'src/invoice/invoice_repository.dart' show InvoiceRepository;
```
