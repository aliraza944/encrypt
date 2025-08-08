**encrypt** is a simple command-line tool to encrypt a file. It's my attempt to create a simple tool that can encrypt any file content with AES256 encryption. 

## You can install it by running the following command:

```bash
git clone github.com/aliraza944/encrypt

cd push-it

go build

go install

```
## Usage

### Encryption
```bash
encrypt -k <32-letter-encryption key> -p <file path>
```
### Decryption
```bash
encrypt -k <32-letter-encryption-key> -p <file path> -m d
```
