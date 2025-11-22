# Fractal Explorer v2 Deployment (Ubuntu 22.04)

Use these steps on a fresh t2.micro/t3.micro EC2 instance. Swap the base path with `/var/www/html/donsmoore.com/fractals/v2` on production if needed.

## 1. Update the OS
```bash
sudo apt update && sudo apt -y upgrade
sudo reboot
```

## 2. Install Apache and enable proxy modules
```bash
sudo apt install -y apache2
sudo a2enmod proxy proxy_http headers
sudo systemctl restart apache2
```

## 3. Install Go 1.22+
```bash
cd /tmp
wget https://go.dev/dl/go1.22.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz
```
Add to shell profile:
```bash
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

## 4. Set project paths
```bash
export PROJECT_ROOT=/var/www/html/fractals/v2
# Production EC2 variant:
# export PROJECT_ROOT=/var/www/html/donsmoore.com/fractals/v2
export FRONTEND_ROOT=$PROJECT_ROOT/frontend
```

## 5. Build the WebAssembly math engine
```bash
cd $PROJECT_ROOT/frontend/wasm
./build.sh
```
This creates `fractal.wasm` and copies `wasm_exec.js` next to it.

## 6. Build the Go backend binary
```bash
cd $PROJECT_ROOT/backend
GOOS=linux GOARCH=amd64 go build -o fractal-backend ./...
sudo install -m 755 fractal-backend /usr/local/bin/fractal-backend
```

## 7. Publish the frontend
If the repository already lives at `$PROJECT_ROOT`, Apache can serve it directly. Otherwise, sync your local `frontend/` directory into `$FRONTEND_ROOT`:
```bash
sudo mkdir -p $FRONTEND_ROOT
sudo rsync -av --delete /path/to/your/frontend/ $FRONTEND_ROOT/
```

## 8. Configure Apache
```bash
sudo cp $PROJECT_ROOT/deployment/apache.conf /etc/apache2/sites-available/fractals-v2.conf
sudo a2ensite fractals-v2.conf
sudo systemctl reload apache2
```

## 9. Install the backend systemd unit
```bash
sudo cp $PROJECT_ROOT/deployment/systemd-go-api.service /etc/systemd/system/fractal-backend.service
sudo systemctl daemon-reload
sudo systemctl enable fractal-backend.service
sudo systemctl start fractal-backend.service
```

## 10. Restart Apache and verify
```bash
sudo systemctl restart apache2
```
Open `http://<public-ip>/fractals/v2/` in a browser.

## 11. Optional high-resolution export check
```bash
curl -o /tmp/tile.png "http://127.0.0.1:8080/api/tile?x=-0.743643887037158704752191506114774&y=0.131825904205311970493132056385139&zoom=4096&size=512"
```
Inspect `/tmp/tile.png` to confirm the backend responds.
