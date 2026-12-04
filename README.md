# kSynerX CDMS
CDMS is a system used to detect and store product data changes. Product data can come through three channels: polling Vietful, receiving webhook callbacks, and uploading Excel. The system must not store old data or duplicate data. When a system crashes and recovers, CDMS must ensure that no data is lost and no data is stored twice. If multiple channels send requests at the same time, the system must ensure each change is stored only once.

## Documentation
- [Requirements Analysis](docs/requirements.md)

## Status
