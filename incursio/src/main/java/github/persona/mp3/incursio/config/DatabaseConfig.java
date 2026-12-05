package github.persona.mp3.incursio.config;

import java.sql.SQLException;
import org.jooq.DSLContext;
import org.jooq.impl.DSL;
import org.springframework.boot.autoconfigure.condition.ConditionalOnMissingBean;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration
public class DatabaseConfig {
	@Bean
	@ConditionalOnMissingBean
	public DSLContext dslContext() throws SQLException {
		// TODO: Not safe
		DSLContext ctx = DSL.using("jdbc:postgresql://localhost:5432/incursio", "incursio", "incursio");
		return ctx;

	}
}
