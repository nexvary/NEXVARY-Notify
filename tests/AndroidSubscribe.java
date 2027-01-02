import java.io.*;
import java.security.KeyStore;
import java.security.cert.CertificateFactory;
import javax.net.ssl.*;
import com.nexvary.notify.Notify;

// Android app_process smoke test. Trust only the fixture certificate within this process.
public final class AndroidSubscribe {
    public static void main(String[] args) throws Exception {
        KeyStore anchors=KeyStore.getInstance(KeyStore.getDefaultType());
        anchors.load(null,null);
        try (InputStream in=new FileInputStream(args[0])) {
            anchors.setCertificateEntry("lab",CertificateFactory.getInstance("X.509").generateCertificate(in));
        }
        TrustManagerFactory managers=TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
        managers.init(anchors);
        SSLContext tls=SSLContext.getInstance("TLS");
        tls.init(null,managers.getTrustManagers(),null);
        HttpsURLConnection.setDefaultSSLSocketFactory(tls.getSocketFactory());
        String token=new BufferedReader(new InputStreamReader(System.in)).readLine();
        Notify device=new Notify("https://127.0.0.1:8082",token);
        if(!device.subscribe("recording.upload.completed")) throw new IOException("subscription failed");
        System.out.println("PASS Android API "+android.os.Build.VERSION.SDK_INT+" TLS subscription");
    }
}
